package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLibraryOnlineTitleSurvivesReloadAndIndexRefresh(t *testing.T) {
	config := t.TempDir()
	path := filepath.Join(t.TempDir(), "wallpaper_123.png")
	writeLibraryTestPNG(t, path)
	l, err := openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	item := OnlineItem{ID: "123", Title: "雨后小镇", Type: 2}
	if err := l.registerOnlineFile(path, item); err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterFile(path); err != nil {
		t.Fatal(err)
	}
	l.Close()
	l, err = openLocalLibrary(config, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	got := l.Snapshot("@downloads")
	if len(got) != 1 || got[0].name != item.Title || got[0].path != libraryTestPath(t, path) {
		t.Fatalf("unexpected named entry: %+v", got)
	}
	if err := os.WriteFile(path, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := l.RegisterFile(path); err != nil {
		t.Fatal(err)
	}
	if got := l.Snapshot("@downloads"); len(got) != 1 || got[0].name != filepath.Base(path) {
		t.Fatalf("replacement inherited old wallpaper title: %+v", got)
	}
}
