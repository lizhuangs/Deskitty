package main

import (
	"os"
	"testing"
	"time"
)

func TestWallpaperImportTiming(t *testing.T) {
	path := os.Getenv("DESKITTY_TEST_IMAGE")
	if path == "" {
		t.Skip("set DESKITTY_TEST_IMAGE to measure a local image import")
	}
	started := time.Now()
	err := importWallpaper(path, t.TempDir(), func(imported string) error {
		info, err := os.Stat(imported)
		if err != nil {
			return err
		}
		t.Logf("image preparation: %s, output: %d bytes", time.Since(started), info.Size())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
