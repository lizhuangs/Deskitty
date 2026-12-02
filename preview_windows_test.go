package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/vivaui/viva/app"
	"golang.org/x/sys/windows"
)

func TestNativePreviewMaximizes(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Windows desktop")
	}
	path := filepath.Join(t.TempDir(), "Deskitty preview smoke.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 160, 90)))
	if closeErr := file.Close(); encodeErr != nil || closeErr != nil {
		t.Fatalf("write fixture: %v, %v", encodeErr, closeErr)
	}
	title, err := windows.UTF16PtrFromString(filepath.Base(path) + " — 图片预览")
	if err != nil {
		t.Fatal(err)
	}
	user32 := windows.NewLazySystemDLL("user32.dll")
	findWindow := user32.NewProc("FindWindowW")
	showWindow := user32.NewProc("ShowWindow")
	var found, maximized bool
	err = app.RunApplication(func(application *app.Application) error {
		preview, err := openImagePreview(application, path)
		if err != nil {
			return err
		}
		application.PostAfter(250*time.Millisecond, func() {
			handle, _, _ := findWindow.Call(0, uintptr(unsafe.Pointer(title)))
			found = handle != 0
			if found {
				showWindow.Call(handle, 3)
			}
			application.PostAfter(250*time.Millisecond, func() {
				maximized = preview.Maximized()
				preview.Close()
			})
		})
		return nil
	})
	if err != nil || !found || !maximized {
		t.Fatalf("native preview: found=%v maximized=%v, %v", found, maximized, err)
	}
}
