package main

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeLibraryTestPNG(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	canvas := image.NewRGBA(image.Rect(0, 0, 4, 4))
	canvas.Set(1, 1, color.RGBA{R: 255, A: 255})
	if err := png.Encode(file, canvas); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func awaitLibraryCount(t *testing.T, l *localLibrary, count int) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if len(l.Snapshot("")) == count {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("expected %d items, got %d, status: %s", count, len(l.Snapshot("")), l.Status())
}

func TestLocalLibraryMergeAndRestore(t *testing.T) {
	root := t.TempDir()
	config := t.TempDir()
	child := filepath.Join(root, "child")
	writeLibraryTestPNG(t, filepath.Join(root, "first.png"))
	writeLibraryTestPNG(t, filepath.Join(child, "second.png"))
	l, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	l.Start(context.Background())
	defer l.Close()
	if err := l.SelectDirectory(root); err != nil {
		t.Fatal(err)
	}
	awaitLibraryCount(t, l, 2)
	if err := l.SelectDirectory(child); err != nil {
		t.Fatal(err)
	}
	l.refresh(context.Background(), child)
	if len(l.Snapshot("")) != 2 {
		t.Fatal("overlapping directories must deduplicate")
	}
	if err := l.UpdatePreferences(func(s *appSettings) { s.LastTab = 2; s.CardSize = 240 }); err != nil {
		t.Fatal(err)
	}
	restored, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Snapshot("")) != 2 || restored.Settings().LatestDirectory != child || restored.Settings().LastTab != 2 {
		t.Fatal("configuration and index must restore")
	}
	if err := l.RemoveDirectory(root); err != nil {
		t.Fatal(err)
	}
	if len(l.Snapshot("")) != 1 {
		t.Fatal("child ownership must survive parent removal")
	}
}

func TestLocalLibraryLatestWatchAndExplicitRegistration(t *testing.T) {
	root := t.TempDir()
	history := filepath.Join(root, "history")
	latest := filepath.Join(root, "latest")
	writeLibraryTestPNG(t, filepath.Join(history, "one.png"))
	writeLibraryTestPNG(t, filepath.Join(latest, "two.png"))
	l, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	l.Start(context.Background())
	defer l.Close()
	if err := l.SelectDirectory(history); err != nil {
		t.Fatal(err)
	}
	awaitLibraryCount(t, l, 1)
	if err := l.SelectDirectory(latest); err != nil {
		t.Fatal(err)
	}
	awaitLibraryCount(t, l, 2)
	writeLibraryTestPNG(t, filepath.Join(latest, "nested", "three.png"))
	awaitLibraryCount(t, l, 3)
	extra := filepath.Join(root, "download", "four.png")
	writeLibraryTestPNG(t, extra)
	if err := l.RegisterFile(extra); err != nil {
		t.Fatal(err)
	}
	if len(l.Snapshot("")) != 4 || l.Settings().LatestDirectory != latest {
		t.Fatal("download must join library without changing watcher")
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if err := l.ForgetFile(extra); err != nil {
		t.Fatal(err)
	}
	if len(l.Snapshot("")) != 3 {
		t.Fatal("deleted media must leave index immediately")
	}
}

func TestLocalLibraryRefreshDownloads(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first.png")
	second := filepath.Join(root, "second.png")
	writeLibraryTestPNG(t, first)
	writeLibraryTestPNG(t, second)
	l, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterFile(first); err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterFile(second); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(first); err != nil {
		t.Fatal(err)
	}
	l.refresh(context.Background(), "@downloads")
	items := l.Snapshot("@downloads")
	if len(items) != 1 || items[0].path != second {
		t.Fatal("refresh must reconcile downloaded media")
	}
	restored, err := openLocalLibrary(l.ConfigDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Snapshot("@downloads")) != 1 {
		t.Fatal("download reconciliation must persist")
	}
}

func TestLocalLibraryConcurrentPreferenceUpdates(t *testing.T) {
	l, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 12)
	for i := 0; i < 12; i++ {
		go func() { results <- l.UpdatePreferences(func(s *appSettings) { s.CardSize++ }) }()
	}
	for i := 0; i < 12; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	restored, err := openLocalLibrary(l.ConfigDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Settings().CardSize != 72 {
		t.Fatal("concurrent successful updates must persist in sequence")
	}
}
