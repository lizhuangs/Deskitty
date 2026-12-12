package app

import (
	"fmt"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeWorkspaceOnlineBrowsing(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_ONLINE") != "1" {
		t.Skip("requires a desktop and the real online API")
	}
	root := t.TempDir()
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	t.Setenv("LANGUAGE", "zh_CN")
	oldLanguage := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(oldLanguage) })
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	x, err := openWallpaperX11()
	if err != nil {
		t.Fatal(err)
	}
	defer x.disconnect(x.conn)
	g := &gallery{cardSize: ui.SliderState{Value: 60}}
	var canvas gfx.Canvas
	var result error
	completed := false
	err = app.RunApplication(func(application *app.Application) error {
		g.application = application
		page := ui.NewPage(ui.PageConfig{View: g.page})
		page.SetApplication(application)
		_, err := application.OpenWindow(ui.Configure(page, app.Config{Title: "Deskitty online acceptance", Width: 920, Height: 640, Invalidator: &g.wake}), &canvas)
		if err != nil {
			return err
		}
		g.initializeWorkspace()
		g.wake.Invalidate()
		finish := func(err error) {
			result = err
			completed = true
			g.stopped = true
			g.closeWorkspace()
			application.Quit()
		}
		deadline := time.Now().Add(65 * time.Second)
		phase := 0
		var check func()
		check = func() {
			if time.Now().After(deadline) {
				finish(fmt.Errorf("online browse timeout: phase %d status %s", phase, g.status))
				return
			}
			window := nativeTestWindow(x, "Deskitty online acceptance")
			switch phase {
			case 0:
				if err := nativeTestClick(x, window, &canvas, "动态壁纸"); err != nil {
					finish(err)
					return
				}
				phase++
			case 1:
				feed := &g.feeds[1]
				if feed.err != "" {
					finish(fmt.Errorf("dynamic: %s", feed.err))
					return
				}
				if len(feed.items) > 0 && len(canvas.Images()) > 0 {
					if len(feed.items) < 72 {
						feed.lists[0].ScrollToEnd()
						g.wake.Invalidate()
						break
					}
					t.Logf("dynamic items=%d, visible images=%d", len(feed.items), len(canvas.Images()))
					if err := nativeTestClick(x, window, &canvas, "静态壁纸"); err != nil {
						finish(err)
						return
					}
					phase++
				}
			case 2:
				feed := &g.feeds[2]
				if feed.err != "" {
					finish(fmt.Errorf("static: %s", feed.err))
					return
				}
				if len(feed.items) > 0 && len(canvas.Images()) > 0 {
					if len(feed.items) < 72 {
						feed.lists[0].ScrollToEnd()
						g.wake.Invalidate()
						break
					}
					t.Logf("static items=%d, visible images=%d", len(feed.items), len(canvas.Images()))
					if err := nativeTestClick(x, window, &canvas, "本地目录"); err != nil {
						finish(err)
						return
					}
					phase++
				}
			case 3:
				if g.tab == 0 {
					finish(nil)
					return
				}
			}
			application.PostAfter(100*time.Millisecond, check)
		}
		application.PostAfter(300*time.Millisecond, check)
		return nil
	})
	if err != nil || result != nil || !completed {
		t.Fatalf("native online: %v / %v completed=%v", err, result, completed)
	}
}

func TestNativeTrayWallpaperCycle(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an X11 test desktop")
	}
	library, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer library.Close()
	path := filepath.Join(t.TempDir(), "wallpaper.png")
	writeLibraryTestPNG(t, path)
	if err := library.RegisterFile(path); err != nil {
		t.Fatal(err)
	}
	for _, interval := range []string{"5m", ""} {
		g := workspaceTestGallery(t)
		g.library = library
		released := false
		release := make(chan struct{})
		g.apply = func(string) error {
			<-release
			return nil
		}
		s := wallpaperSchedule{preferences: wallpaperPreferences{Interval: interval, Static: true, Source: sourceLocal}}
		cancelled, completed := false, false
		s.stopTimer = func() { cancelled = true }
		err := app.RunApplication(func(application *app.Application) error {
			g.application = application
			if _, err := application.OpenWindow(app.Config{Title: "Tray rotation test", Width: 100, Height: 100}, &gfx.Canvas{}); err != nil {
				return err
			}
			s.switchNow(g)
			deadline := time.Now().Add(4 * time.Second)
			var check func()
			check = func() {
				if g.applying && !released {
					if !cancelled || s.stopTimer != nil {
						t.Error("old cycle still armed during wallpaper change")
					}
					close(release)
					released = true
				}
				if g.active == path {
					completed = len(g.history.entries) == 1 && g.history.entries[0].path == path && (s.stopTimer != nil) == (interval != "")
					s.stop()
					application.Quit()
				} else if time.Now().After(deadline) {
					application.Quit()
				} else {
					application.PostAfter(10*time.Millisecond, check)
				}
			}
			application.PostAfter(10*time.Millisecond, check)
			return nil
		})
		if !released {
			close(release)
		}
		if err != nil || !completed {
			t.Fatalf("tray rotation interval %q: completed=%t, err=%v", interval, completed, err)
		}
	}
}
