package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

func TestNativeProgressivePreviewKeepsWindow(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_PREVIEW") != "1" {
		t.Skip("requires a native desktop")
	}
	x, err := openWallpaperX11()
	if err != nil {
		t.Fatal(err)
	}
	defer x.disconnect(x.conn)
	const title = "Deskitty progressive preview acceptance"
	release := make(chan struct{})
	completed := make(chan struct{})
	seed := gfx.Bitmap{Width: 16, Height: 9, Stride: 64, Pix: make([]byte, 16*9*4), ID: 431}
	var result error
	err = app.RunApplication(func(application *app.Application) error {
		window, err := openProgressiveImagePreview(application, title, seed, func(ctx context.Context) (gfx.Bitmap, error) {
			select {
			case <-release:
			case <-ctx.Done():
				return gfx.Bitmap{}, ctx.Err()
			}
			close(completed)
			return seed, nil
		})
		if err != nil {
			return err
		}
		application.PostAfter(250*time.Millisecond, func() {
			id := nativeTestWindow(x, title)
			if id == 0 {
				result = fmt.Errorf("preview not open while high resolution load waits")
			}
			close(release)
			deadline := time.Now().Add(3 * time.Second)
			var check func()
			check = func() {
				select {
				case <-completed:
					if id != nativeTestWindow(x, title) {
						result = fmt.Errorf("preview window was replaced")
					}
					window.Close()
					application.Quit()
					return
				default:
					if time.Now().After(deadline) {
						result = fmt.Errorf("preview load timeout")
						application.Quit()
						return
					}
					application.PostAfter(20*time.Millisecond, check)
				}
			}
			application.PostAfter(100*time.Millisecond, check)
		})
		return nil
	})
	if err != nil || result != nil {
		t.Fatalf("progressive preview: %v / %v", err, result)
	}
}
