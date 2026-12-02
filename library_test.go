package main

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestScanMedia(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "static"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string]string{"static/a.PNG": "12345", "b.jpg": "12", "clip.mp4": "123456", "notes.txt": "1"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	items, err := scanMedia(context.Background(), root)
	if err != nil || len(items) != 3 || !items[0].isVideo || items[1].name != "a.PNG" || items[2].size != 2 {
		t.Fatalf("scanMedia: %+v, %v", items, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := scanMedia(ctx, root); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled scan: %v", err)
	}
	if _, err := scanMedia(context.Background(), filepath.Join(root, "missing")); err == nil {
		t.Fatal("missing directory was accepted")
	}
}

func TestScanIncludesNestedMP4(t *testing.T) {
	root := t.TempDir()
	clip := filepath.Join(root, "dynamic", "sample.MP4")
	if err := os.MkdirAll(filepath.Dir(clip), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(clip, []byte("video fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	items, err := scanMedia(context.Background(), root)
	if err != nil || len(items) != 1 || items[0].path != clip || !items[0].isVideo {
		t.Fatalf("unexpected media: %+v, %v", items, err)
	}
}

func TestLoadBitmapUsesImageContents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "素材.jpg")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	source := image.NewNRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			source.SetNRGBA(x, y, color.NRGBA{R: 200, G: 80, B: 20, A: 128})
		}
	}
	if err := png.Encode(file, source); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	bitmap, err := loadBitmap(path, 100)
	if err != nil || bitmap.Width != 100 || bitmap.Height != 50 {
		t.Fatalf("loadBitmap: %dx%d, %v", bitmap.Width, bitmap.Height, err)
	}
	for i, want := range []byte{10, 40, 100, 128} {
		if got := bitmap.Pix[i]; got != want {
			t.Fatalf("premultiplied BGRA channel %d = %d, want %d", i, got, want)
		}
	}
	if _, err := loadBitmap(path+".missing", 100); err == nil {
		t.Fatal("missing image was accepted")
	}
}

func TestSampleLibrary(t *testing.T) {
	root := os.Getenv("DESKITTY_TEST_LIBRARY")
	if root == "" {
		t.Skip("requires a local wallpaper library")
	}
	items, err := scanMedia(context.Background(), root)
	if err != nil || len(items) == 0 {
		t.Fatalf("sample scan returned %d images: %v", len(items), err)
	}
	images, videos := 0, 0
	for _, item := range items {
		if item.isVideo {
			videos++
			continue
		}
		if _, err := loadBitmap(item.path, 192); err != nil {
			t.Errorf("thumbnail for %q: %v", item.name, err)
		}
		images++
	}
	t.Logf("generated %d image thumbnails, discovered %d videos", images, videos)
}
