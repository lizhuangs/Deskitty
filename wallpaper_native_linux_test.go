package main

import (
	"image"
	"image/color"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeStaticWallpaper(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Deepin X11 desktop")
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
	root := filepath.Join(t.TempDir(), "中文 图片")
	t.Setenv("XDG_DATA_HOME", root)
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "source.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	picture := image.NewRGBA(image.Rect(0, 0, 160, 90))
	for y := 0; y < 90; y++ {
		for x := 0; x < 160; x++ {
			picture.Set(x, y, color.RGBA{20, 80, 160, 255})
		}
	}
	encodeErr := png.Encode(file, picture)
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatalf("fixture: %v %v", encodeErr, closeErr)
	}
	if err := applyStaticWallpaper(path); err != nil {
		t.Fatal(err)
	}
	current, err := ddeBackground(monitor)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(current)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeImage(u.Path); err != nil {
		t.Fatalf("imported wallpaper: %v", err)
	}
	if sameBackground(current, original) {
		t.Fatal("static wallpaper did not change")
	}
}
