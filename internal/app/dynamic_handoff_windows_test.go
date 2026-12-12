package app

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

func TestNativeDesktopVideoSwitchReleasesPreviousPlayer(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Windows desktop")
	}
	path := sampleVideo(t)
	var playbackErr error
	err := app.RunApplication(func(application *app.Application) error {
		// 保留控制窗口，防止两段视频之间无窗口导致事件循环退出。
		control, err := application.OpenWindow(app.Config{Title: "Deskitty switch test", Width: 64, Height: 64}, new(gfx.Canvas))
		if err != nil {
			return err
		}
		control.Hide()
		g := &gallery{application: application}
		stop := func() {
			g.stopped = true
			g.dynamic.close()
			g.pending.close()
			control.Close()
		}
		cancelTimeout := application.PostAfter(30*time.Second, func() {
			playbackErr = fmt.Errorf("video handoff timed out")
			stop()
		})
		var next func(int)
		next = func(remaining int) {
			previous := g.dynamic
			g.startDesktopVideo(path, func(err error) {
				if err == nil && previous != nil && (!previous.closed || !previous.window.Closed()) {
					err = fmt.Errorf("new video ready before previous window and player were released")
				}
				if err == nil && remaining == 1 {
					g.startDesktopVideo(path+".missing", func(switchErr error) {
						if switchErr == nil || g.active != path || g.dynamic == nil || !g.dynamic.healthy() {
							playbackErr = fmt.Errorf("failed switch did not restore previous video: %v", switchErr)
						}
						cancelTimeout()
						stop()
					})
					return
				}
				if err != nil {
					playbackErr = err
					cancelTimeout()
					stop()
					return
				}
				application.Post(func() { next(remaining - 1) })
			})
		}
		next(4)
		return nil
	})
	if err != nil || playbackErr != nil {
		t.Fatalf("video handoff: application=%v playback=%v", err, playbackErr)
	}
}
