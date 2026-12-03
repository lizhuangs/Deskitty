package main

import (
	"os"
	"testing"
	"time"
)

func TestNativeStaticWallpaperTiming(t *testing.T) {
	path := os.Getenv("DESKITTY_TEST_IMAGE")
	if path == "" || os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires a local image and an interactive Deepin desktop")
	}
	monitor, err := primaryMonitor()
	if err != nil {
		t.Fatal(err)
	}
	original, err := ddeBackground(monitor)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := setDDEBackground(original, monitor); err != nil {
			t.Error(err)
		}
	}()
	started := time.Now()
	err = importWallpaper(path, t.TempDir(), func(imported string) error {
		t.Logf("prepare: %s", time.Since(started))
		setStarted := time.Now()
		err := setDesktopWallpaper(imported)
		t.Logf("DDE set and confirmation: %s", time.Since(setStarted))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("total: %s", time.Since(started))
}
