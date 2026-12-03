package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestNativeGalleryInputDuringWallpaper(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires a Deepin X11 desktop")
	}
	path := testVideo(t)
	x, err := openWallpaperX11()
	if err != nil {
		t.Fatal(err)
	}
	defer x.disconnect(x.conn)
	g := &gallery{cardSize: ui.SliderState{Value: 60}, apply: applyStaticWallpaper}
	var canvas gfx.Canvas
	var result error
	completed := false
	err = app.RunApplication(func(application *app.Application) error {
		g.application = application
		page := ui.NewPage(ui.PageConfig{View: g.page})
		page.SetApplication(application)
		config := ui.Configure(page, app.Config{
			Title: "Deskitty input regression", Width: 920, Height: 640, Invalidator: &g.wake,
		})
		_, err := application.OpenWindow(config, &canvas)
		if err != nil {
			return err
		}
		finish := func(err error) {
			result, completed = err, true
			g.stopped = true
			g.dynamic.close()
			g.pending.close()
			application.Quit()
		}
		application.PostAfter(300*time.Millisecond, func() {
			window := nativeTestWindow(x, "Deskitty input regression")
			if err := nativeTestClick(x, window, &canvas, "图片"); err != nil {
				finish(err)
				return
			}
			application.PostAfter(200*time.Millisecond, func() {
				if g.filter != 1 {
					finish(fmt.Errorf("baseline click failed: filter=%d", g.filter))
					return
				}
				t.Log("baseline button click processed")
				g.setDynamicWallpaper(path)
				deadline := time.Now().Add(10 * time.Second)
				var check func()
				check = func() {
					if g.dynamic == nil || g.applying {
						if time.Now().After(deadline) {
							finish(fmt.Errorf("wallpaper setup: %s", g.status))
							return
						}
						application.PostAfter(100*time.Millisecond, check)
						return
					}
					t.Log("wallpaper is playing; clicking gallery filter")
					if err := nativeTestClick(x, window, &canvas, "视频"); err != nil {
						finish(err)
						return
					}
					application.PostAfter(500*time.Millisecond, func() {
						if g.filter != 2 {
							finish(fmt.Errorf("gallery ignored click while video plays: filter=%d", g.filter))
							return
						}
						if err := nativeTestClick(x, window, &canvas, "停止动态壁纸"); err != nil {
							finish(err)
							return
						}
						application.PostAfter(500*time.Millisecond, func() {
							if g.dynamic != nil || g.applying {
								finish(fmt.Errorf("stop button did not stop wallpaper"))
								return
							}
							finish(nil)
						})
					})
				}
				application.PostAfter(100*time.Millisecond, check)
			})
		})
		return nil
	})
	if err != nil || result != nil || !completed {
		t.Fatalf("gallery interaction: %v / %v completed=%v", err, result, completed)
	}
}
