package app

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
	"unsafe"

	"github.com/vivaui/viva/app"
)

func TestDesktopBackgroundClosedDuringAcquire(t *testing.T) {
	s := &desktopVideo{}
	queue := make(chan func(), 1)
	started, resume := make(chan struct{}), make(chan struct{})
	lease := &desktopBackgroundLease{refs: 2}
	var result error
	s.acquireBackground(func(fn func()) { queue <- fn }, func() (*desktopBackgroundLease, error) {
		close(started)
		<-resume
		return lease, nil
	}, func(err error) { result = err })
	<-started
	s.closed = true
	close(s.stopLease)
	close(resume)
	select {
	case <-s.leaseDone:
	case <-time.After(time.Second):
		t.Fatal("lease was not released without a UI event loop")
	}
	(<-queue)()
	if result == nil || s.background != nil || lease.refs != 1 {
		t.Fatalf("stale lease: result=%v refs=%d", result, lease.refs)
	}
}

func TestNativeDesktopVideo(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Deepin X11 desktop")
	}
	path := testVideo(t)
	x, err := openWallpaperX11()
	if err != nil {
		t.Fatal(err)
	}
	defer x.disconnect(x.conn)
	checkVisual := prepareDesktopVisualTest(t, x)
	var session *desktopVideo
	var playbackErr error
	var original, monitor string
	var workspace int
	var originalOpacity []uint32
	focus := desktopTestFocus(x)
	err = app.RunApplication(func(application *app.Application) error {
		session, playbackErr = openDesktopVideo(application, path)
		if playbackErr != nil {
			return playbackErr
		}
		monitor, workspace = session.monitor, session.workspace
		originalOpacity = x.windowList(session.host, x.atom(desktopOpacityProperty))
		original, playbackErr = readWorkspaceBackground(monitor, workspace)
		finish := func(err error) {
			playbackErr = err
			session.close()
			application.Quit()
		}
		if playbackErr != nil {
			finish(playbackErr)
			return nil
		}
		session.waitAndAttach(application, func(err error) {
			if err != nil {
				finish(err)
				return
			}
			frames, position := session.frames, session.player.Position()
			delay := 600 * time.Millisecond
			// DDE 确认配置后，KWin 与壁纸组件仍有独立的背景切换动画。
			if os.Getenv("DESKITTY_TEST_DESKTOP_VISUAL") == "1" {
				delay = 3 * time.Second
			}
			if hold, _ := strconv.Atoi(os.Getenv("DESKITTY_TEST_HOLD")); hold > 0 {
				delay = time.Duration(min(hold, 20)) * time.Second
			}
			application.PostAfter(delay, func() {
				_, below := x.managedOrder(session.handle, session.host)
				switch {
				case !session.healthy() || !below:
					finish(fmt.Errorf("video window is not healthy below the DDE desktop"))
				case focus == 0 || desktopTestFocus(x) != focus:
					finish(fmt.Errorf("opening video changed X11 input focus"))
				case session.frames <= frames || session.player.Position() == position:
					finish(fmt.Errorf("video stopped rendering under the DDE desktop"))
				default:
					finish(checkVisual())
				}
			})
		})
		return nil
	})
	if session != nil {
		session.close()
	}
	desktopWorkers.Wait()
	if original != "" {
		current, restoreErr := readWorkspaceBackground(monitor, workspace)
		if restoreErr != nil || !sameBackground(current, original) {
			t.Errorf("desktop background after exit = %q, want %q (error: %v)", current, original, restoreErr)
		}
	}
	if err != nil || playbackErr != nil {
		t.Fatalf("desktop playback: %v, playback: %v", err, playbackErr)
	}
	if current := x.windowList(session.host, x.atom(desktopOpacityProperty)); !slices.Equal(current, originalOpacity) {
		t.Errorf("desktop opacity after exit = %v, want %v", current, originalOpacity)
	}
	if visible, _ := x.windowFlags(session.handle); visible {
		t.Fatal("wallpaper window is still mapped after exit")
	}
}

func desktopTestFocus(x *wallpaperX11) uint32 {
	reply := x.inputFocusReply(x.conn, x.inputFocus(x.conn), nil)
	if reply == nil {
		return 0
	}
	defer x.free(reply)
	return *(*uint32)(unsafe.Add(reply, 8))
}
