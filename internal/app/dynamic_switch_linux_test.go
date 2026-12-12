package app

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

func TestNativeDesktopWallpaperSwitching(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Deepin X11 desktop")
	}
	videoPath := testVideo(t)
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	imagePath := filepath.Join(dir, "static.png")
	file, err := os.Create(imagePath)
	if err != nil {
		t.Fatal(err)
	}
	picture := image.NewRGBA(image.Rect(0, 0, 160, 90))
	for y := range 90 {
		for x := range 160 {
			picture.SetRGBA(x, y, color.RGBA{31, 98, 174, 255})
		}
	}
	if err := errors.Join(png.Encode(file, picture), file.Close()); err != nil {
		t.Fatal(err)
	}

	monitor, err := primaryMonitor()
	if err != nil {
		t.Fatal(err)
	}
	x11, err := openWallpaperX11()
	if err != nil {
		t.Fatal(err)
	}
	workspace := x11.currentWorkspace()
	x11.disconnect(x11.conn)
	original, err := readWorkspaceBackground(monitor, workspace)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := setWorkspaceBackground(original, monitor, workspace); err != nil {
			t.Errorf("restore original desktop background: %v", err)
		}
	}()

	checkBackground := func(step, want string) error {
		current, err := readWorkspaceBackground(monitor, workspace)
		if err != nil {
			return err
		}
		if !sameBackground(current, want) {
			return fmt.Errorf("%s: wallpaper = %q, want %q", step, current, want)
		}
		return nil
	}

	var sessions []*desktopVideo
	closeSessions := func() {
		for _, session := range sessions {
			session.close()
		}
	}
	defer desktopWorkers.Wait()
	defer closeSessions()
	var flowErr error
	completed := false
	err = app.RunApplication(func(application *app.Application) error {
		if _, err := application.OpenWindow(app.Config{Title: "Deskitty wallpaper switch test", Width: 240, Height: 120}, new(gfx.Canvas)); err != nil {
			return err
		}
		finish := func(err error) {
			flowErr = err
			completed = true
			closeSessions()
			application.Quit()
		}
		open := func(name string, attached func(*desktopVideo)) {
			session, err := openDesktopVideo(application, videoPath)
			if err != nil {
				finish(fmt.Errorf("open video %s: %w", name, err))
				return
			}
			sessions = append(sessions, session)
			session.waitAndAttach(application, func(err error) {
				if err != nil {
					finish(fmt.Errorf("attach video %s: %w", name, err))
					return
				}
				attached(session)
			})
		}
		open("A", func(a *desktopVideo) {
			if err := checkBackground("after A attaches", a.background.URI); err != nil {
				finish(err)
				return
			}
			open("B", func(b *desktopVideo) {
				if !a.healthy() || !b.healthy() || a.background != b.background {
					finish(errors.New("A and B did not share a live desktop background lease"))
					return
				}
				a.close()
				frames := b.frames
				deadline := time.Now().Add(4 * time.Second)
				var checkFrame func()
				checkFrame = func() {
					if !b.healthy() {
						finish(errors.New("B lost its desktop window or player after A closed"))
						return
					}
					if b.frames <= frames && time.Now().Before(deadline) {
						application.PostAfter(100*time.Millisecond, checkFrame)
						return
					}
					if b.frames <= frames {
						finish(errors.New("B stopped rendering after A closed"))
						return
					}
					if err := checkBackground("after A closes", b.background.URI); err != nil {
						finish(err)
						return
					}
					if err := applyStaticWallpaper(imagePath); err != nil {
						finish(fmt.Errorf("apply static wallpaper: %w", err))
						return
					}
					static, err := readWorkspaceBackground(monitor, workspace)
					if err != nil {
						finish(err)
						return
					}
					if sameBackground(static, original) || sameBackground(static, b.background.URI) {
						finish(fmt.Errorf("static wallpaper was not applied: %q", static))
						return
					}
					b.close()
					<-b.leaseDone
					if err := checkBackground("after B closes", static); err != nil {
						finish(err)
						return
					}
					open("C", func(c *desktopVideo) {
						if err := checkBackground("after C attaches", c.background.URI); err != nil {
							finish(err)
							return
						}
						c.close()
						<-c.leaseDone
						finish(checkBackground("after C closes", static))
					})
				}
				application.PostAfter(600*time.Millisecond, checkFrame)
			})
		})
		return nil
	})
	if err != nil || flowErr != nil {
		t.Fatal(errors.Join(err, flowErr))
	}
	if !completed {
		t.Fatal("application exited before the wallpaper switching test finished")
	}
}
