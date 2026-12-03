package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDownloadDirectoryChangePreservesCachePins(t *testing.T) {
	m := NewDownloadManager(NewOnlineClient(), t.TempDir(), filepath.Join(t.TempDir(), "old"))
	folder := filepath.Join(m.CacheDir, "preview", "static")
	if err := os.MkdirAll(folder, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "wallpaper_12.png")
	if err := os.WriteFile(path, []byte("cached preview"), 0644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	release := m.Pin(path)
	changed := m.WithDownloadDirectory(filepath.Join(t.TempDir(), "new"))
	changed.TrimCache(0)
	if _, err := os.Stat(path); err != nil {
		t.Fatal("directory switch lost active preview pin", err)
	}
	if changed.DownloadDir == m.DownloadDir || changed.CacheDir != m.CacheDir {
		t.Fatal("download directory isolation failed")
	}
	release()
	changed.TrimCache(0)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("released cache was not trimmed")
	}
}

func TestDownloadDirectoryProtectsPermanentFilesFromCache(t *testing.T) {
	root := t.TempDir()
	cache, permanent := filepath.Join(root, "cache"), filepath.Join(root, "wallpapers")
	if err := ValidateDownloadDirectory(cache, permanent); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{cache, filepath.Join(cache, "preview"), root} {
		if err := ValidateDownloadDirectory(cache, dir); err == nil {
			t.Fatalf("overlapping download directory accepted: %s", dir)
		}
	}
}
