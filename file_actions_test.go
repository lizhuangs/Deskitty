package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPermanentlyDeleteLocalFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "wallpaper sample.jpg")
	other := filepath.Join(directory, "other.jpg")
	for _, name := range []string{path, other} {
		if err := os.WriteFile(name, []byte("sample wallpaper"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := permanentlyDeleteLocalFile(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("selected file still exists: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatalf("unselected file changed: %v", err)
	}
}

func TestLocalFileActionPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallpaper.jpg")
	if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := localFileActionPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != path {
		t.Fatalf("path = %q, want %q", got, path)
	}
}
