package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
)

func sampleVideo(t *testing.T) string {
	t.Helper()
	root := os.Getenv("DESKITTY_TEST_LIBRARY")
	if root == "" {
		t.Skip("requires a local wallpaper library")
	}
	items, err := scanMedia(context.Background(), filepath.Join(root, "dynamic"))
	if err != nil {
		t.Fatal(err)
	}
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].isVideo {
			return items[i].path
		}
	}
	t.Fatal("sample library contains no MP4")
	return ""
}

func TestNativeVideoThumbnail(t *testing.T) {
	path := sampleVideo(t)
	bitmap, err := videoThumbnail(path, 640)
	if err != nil {
		t.Fatal(err)
	}
	if bitmap.Width < 16 || bitmap.Height < 16 || len(bitmap.Pix) != bitmap.Width*bitmap.Height*4 {
		t.Fatalf("invalid video thumbnail: %dx%d", bitmap.Width, bitmap.Height)
	}
	if _, err := videoThumbnail(path+".missing", 640); err == nil {
		t.Fatal("missing video unexpectedly returned a thumbnail")
	}
}

func TestNativeVideoPreviewOpens(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Windows desktop")
	}
	path := sampleVideo(t)
	var shown bool
	err := app.RunApplication(func(application *app.Application) error {
		window, err := openVideoPreview(application, path)
		if err != nil {
			return err
		}
		application.PostAfter(700*time.Millisecond, func() {
			bounds, ok := window.Frame()
			shown = ok && bounds.Width > 0 && bounds.Height > 0
			window.Close()
		})
		return nil
	})
	if err != nil || !shown {
		t.Fatalf("native video preview: shown=%v, %v", shown, err)
	}
}

func TestNativeDesktopVideo(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Windows desktop")
	}
	path := sampleVideo(t)
	var playbackErr error
	var handle uintptr
	err := app.RunApplication(func(application *app.Application) error {
		session, err := openDesktopVideo(application, path)
		if err != nil {
			return err
		}
		handle = session.handle
		session.waitAndAttach(application, func(err error) {
			if err != nil {
				playbackErr = err
				session.close()
				return
			}
			start := session.player.Position()
			frames := session.frames
			style, _, _ := getWindowLong.Call(session.handle, windowStyle)
			extended, _, _ := getWindowLong.Call(session.handle, extendedStyle)
			if style&0x48000000 != 0x48000000 || extended&0x00040008 != 0 {
				playbackErr = fmt.Errorf("unexpected wallpaper window styles: %#x/%#x", style, extended)
				session.close()
				return
			}
			application.PostAfter(500*time.Millisecond, func() {
				if !session.healthy() || session.frames <= frames || session.player.Position() == start {
					playbackErr = fmt.Errorf("desktop video did not render and advance while attached")
					session.close()
					return
				}
				duration := session.player.Duration()
				if duration <= 0 {
					playbackErr = fmt.Errorf("desktop video duration is unavailable")
					session.close()
					return
				}
				session.player.Seek(max(0, duration-200*time.Millisecond))
				application.PostAfter(1800*time.Millisecond, func() {
					position := session.player.Position()
					if !session.player.Playing() || position >= duration-200*time.Millisecond {
						playbackErr = fmt.Errorf("desktop video did not loop: position=%v duration=%v", position, duration)
					}
					session.close()
				})
			})
		})
		return nil
	})
	if err != nil || playbackErr != nil || processOf(handle) != 0 {
		t.Fatalf("desktop video: %v, playback %v, remaining window process %d", err, playbackErr, processOf(handle))
	}
}
