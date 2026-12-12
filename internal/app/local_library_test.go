package app

import (
	"context"
	"crypto/md5"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"deskitty/internal/jsonfile"
)

func libraryTestPath(t *testing.T, path string) string {
	t.Helper()
	path, err := canonicalLibraryPath(path)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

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
	child = libraryTestPath(t, child)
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
	if len(l.Snapshot("")) != 4 || l.Settings().LatestDirectory != libraryTestPath(t, latest) {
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
	if len(items) != 1 || items[0].path != libraryTestPath(t, second) {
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

func TestLocalLibraryMigratesJSONToSQLite(t *testing.T) {
	config, media := t.TempDir(), t.TempDir()
	path := filepath.Join(media, "wallpaper.png")
	writeLibraryTestPNG(t, path)
	legacy := filepath.Join(config, "library.json")
	if err := jsonfile.Write(legacy, map[string][]libraryEntry{
		"": {{Path: path}},
	}); err != nil {
		t.Fatal(err)
	}
	library, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Snapshot("@downloads")) != 1 {
		t.Fatal("expected migrated download")
	}
	if _, err := os.Stat(filepath.Join(config, "library.sqlite")); err != nil {
		t.Fatal(err)
	}
	if err := library.ForgetFile(path); err != nil {
		t.Fatal(err)
	}
	restored, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Snapshot("")) != 0 {
		t.Fatal("legacy JSON was imported again")
	}
}

func TestLocalLibrarySQLiteSharesMD5AcrossPaths(t *testing.T) {
	config, directory := t.TempDir(), t.TempDir()
	first := filepath.Join(directory, "first.png")
	second := filepath.Join(directory, "second.png")
	writeLibraryTestPNG(t, first)
	writeLibraryTestPNG(t, second)
	library, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.SelectDirectory(directory); err != nil {
		t.Fatal(err)
	}
	awaitLibraryCount(t, library, 2)
	if err := library.RegisterFile(first); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	db, err := openLibraryIndex(config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var digest string
	if err := db.QueryRow("SELECT md5 FROM media").Scan(&digest); err != nil {
		t.Fatal(err)
	}
	if digest != fmt.Sprintf("%x", md5.Sum(content)) {
		t.Fatalf("unexpected file digest: %s", digest)
	}
	var media, paths int
	if err := db.QueryRow("SELECT (SELECT count(*) FROM media), (SELECT count(*) FROM media_paths)").Scan(&media, &paths); err != nil {
		t.Fatal(err)
	}
	if media != 1 || paths != 3 {
		t.Fatalf("expected 1 media row and 3 path records, got %d and %d", media, paths)
	}
	if err := library.ForgetFile(first); err != nil {
		t.Fatal(err)
	}
	restored, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	items := restored.Snapshot("")
	if len(items) != 1 || items[0].path != libraryTestPath(t, second) {
		t.Fatal("second path must survive removal of the first")
	}
}

func TestLocalLibraryUIIgnoresBusyIndexWriter(t *testing.T) {
	library, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing.png")
	library.entries[""] = []libraryEntry{{Path: missing}}
	g := &gallery{workspaceState: workspaceState{library: library}}
	library.persistMu.Lock()
	done := make(chan error, 1)
	go func() {
		g.syncLocal()
		done <- library.UpdatePreferences(func(s *appSettings) { s.Language = "en" })
	}()
	select {
	case err := <-done:
		library.persistMu.Unlock()
		if err != nil || library.Settings().Language != "en" || len(g.pictures) != 1 {
			t.Fatalf("unexpected settings or snapshot: %v, pictures=%d", err, len(g.pictures))
		}
	case <-time.After(2 * time.Second):
		library.persistMu.Unlock()
		<-done
		t.Fatal("UI waited for the SQLite writer")
	}
	library.pruneMissing("", nil)
	g.syncLocal()
	if len(g.pictures) != 0 {
		t.Fatal("background pruning did not update the snapshot")
	}
}

func TestLocalLibrarySnapshotPrunesMissingSQLitePaths(t *testing.T) {
	config, directory := t.TempDir(), t.TempDir()
	missingDirectory := filepath.Join(directory, "removed")
	missing := filepath.Join(missingDirectory, "missing.png")
	survivor := filepath.Join(directory, "kept.png")
	writeLibraryTestPNG(t, missing)
	writeLibraryTestPNG(t, survivor)
	library, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := library.SelectDirectory(missingDirectory); err != nil {
		t.Fatal(err)
	}
	awaitLibraryCount(t, library, 1)
	for _, path := range []string{missing, survivor} {
		if err := library.RegisterFile(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(missing); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(missingDirectory); err != nil {
		t.Fatal(err)
	}
	items := library.Snapshot(libraryTestPath(t, missingDirectory))
	if len(items) != 0 {
		t.Fatal("snapshot includes a deleted file")
	}
	index, err := loadLibraryIndex(config)
	if err != nil {
		t.Fatal(err)
	}
	if len(index) != 1 || len(index[""]) != 1 || index[""][0].Path != libraryTestPath(t, survivor) {
		t.Fatalf("expected only the surviving path in SQLite, got %v", index)
	}
	if err := os.Remove(survivor); err != nil {
		t.Fatal(err)
	}
	if items := library.Snapshot("@downloads"); len(items) != 0 {
		t.Fatal("downloads snapshot includes a deleted file")
	}
	db, err := openLibraryIndex(config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT count(*) FROM media").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected orphaned media record to be removed, got %d records", count)
	}
}
