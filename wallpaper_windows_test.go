package main

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"
)

func TestImportWallpaper(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "素材.jpg")
	file, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, image.NewRGBA(image.Rect(0, 0, 10, 10)))
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("write fixture: %v, %v", err, closeErr)
	}
	dir := filepath.Join(root, "wallpapers")
	rejected := errors.New("wallpaper policy rejected request")
	if err := importWallpaper(source, dir, func(string) error { return rejected }); !errors.Is(err, rejected) {
		t.Fatalf("import failure: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("rejected wallpaper retained: %v, %v", entries, err)
	}
	var applied string
	if err := importWallpaper(source, dir, func(path string) error {
		applied = path
		_, err := decodeImage(path)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(applied); err != nil {
		t.Fatal(err)
	}
}

func TestWindowsWallpaperReadOnly(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Windows desktop")
	}
	err := withPrimaryWallpaperMonitor(func(desktop *desktopWallpaper, monitor *uint16) error {
		var path *uint16
		result, _, _ := syscall.SyscallN(desktop.vtable.getWallpaper,
			uintptr(unsafe.Pointer(desktop)), uintptr(unsafe.Pointer(monitor)), uintptr(unsafe.Pointer(&path)))
		if path != nil {
			coTaskMemFree.Call(uintptr(unsafe.Pointer(path)))
		}
		return checkHRESULT("GetWallpaper", result)
	})
	if err != nil {
		t.Fatal(err)
	}
}
