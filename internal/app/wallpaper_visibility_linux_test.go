package app

import (
	"os"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui/video"
)

func TestBlockingWindowState(t *testing.T) {
	for _, tc := range []struct {
		flags []uint32
		want  bool
	}{
		{nil, false}, {[]uint32{1}, true}, {[]uint32{2}, false},
		{[]uint32{3}, false}, {[]uint32{3, 2}, true},
	} {
		if got := blockingWindowState(tc.flags, 1, 2, 3); got != tc.want {
			t.Errorf("flags %v: got %v", tc.flags, got)
		}
	}
}

func TestSessionLockExpiresWithVideo(t *testing.T) {
	g := gallery{dynamic: &desktopVideo{}}
	g.dynamic.locked.Store(true)
	if !g.desktopInactive() {
		t.Fatal("locked session treated as active")
	}
	g.dynamic = nil
	if g.desktopInactive() {
		t.Fatal("retired video blocked future rotation")
	}
}

func TestNativePlaybackVisibility(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_X11") != "1" {
		t.Skip("requires a Deepin X11 desktop")
	}
	x, err := openWallpaperX11()
	if err != nil {
		t.Fatal(err)
	}
	defer x.disconnect(x.conn)
	rect, err := readDesktopRect(runWallpaperBusctl)
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := newFFmpegDecoder(testVideo(t), 320)
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()
	const title = "Deskitty visibility test"
	checked := false
	err = app.RunApplication(func(application *app.Application) error {
		config := app.Config{Title: title, Width: 640, Height: 480, Maximized: true,
			Origin: &gfx.Point{X: 100, Y: 100}}
		if _, err := application.OpenWindow(config, new(gfx.Canvas)); err != nil {
			return err
		}
		application.PostAfter(time.Second, func() {
			defer application.Quit()
			id := nativeTestWindow(x, title)
			if id == 0 || !x.containsMonitorCenter(id, rect) {
				t.Error("test window does not cover the primary monitor center")
				return
			}
			s := &desktopVideo{x11: x, rect: rect, workspace: x.currentWorkspace(), player: video.NewDecoder(decoder)}
			defer s.player.Close()
			s.player.Play()
			g := &gallery{}
			g.library = &localLibrary{}
			for _, step := range []struct{ keep, locked, playing bool }{
				{false, false, false},
				{true, false, true},
				{true, true, false},
				{true, false, true},
			} {
				g.library.settings.Wallpaper.KeepPlayingWhenCovered = step.keep
				s.locked.Store(step.locked)
				g.updatePlaybackVisibility(s)
				if s.player.Playing() != step.playing {
					t.Errorf("unexpected playback state for %+v", step)
				}
			}
			checked = true
		})
		return nil
	})
	if err != nil || !checked {
		t.Fatalf("visibility check completed=%t, err=%v", checked, err)
	}
}
