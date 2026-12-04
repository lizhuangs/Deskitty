package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestDarwinDynamicWallpaperReportsUnsupported(t *testing.T) {
	session, err := openDesktopVideo(nil, "example.mp4")
	if session != nil || !errors.Is(err, errDarwinDynamicWallpaper) {
		t.Fatalf("openDesktopVideo = (%v, %v), want an unsupported error", session, err)
	}
}

func TestDarwinMissingVideoThumbnailFails(t *testing.T) {
	bitmap, err := videoThumbnail(filepath.Join(t.TempDir(), "missing.mp4"), 80)
	if err == nil || len(bitmap.Pix) != 0 {
		t.Fatalf("videoThumbnail = (%v, %v), want an empty bitmap and error", bitmap, err)
	}
}
