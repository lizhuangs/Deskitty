package app

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

func TestNativeWindowGeometryRestore(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_WINDOW_STATE") != "1" {
		t.Skip("requires a native X11 desktop")
	}
	configDir := t.TempDir()
	targetWidth, targetHeight := 780, 550
	if currentWindowScale() >= 2 {
		targetWidth, targetHeight = 600, 430
	}
	var original gfx.Rect
	for pass := 0; pass < 4; pass++ {
		state, err := openWindowState(configDir)
		if err != nil {
			t.Fatal(err)
		}
		if pass == 2 {
			state.geometry.Maximized = true
		}
		var got gfx.Rect
		var maximized bool
		err = app.RunApplication(func(application *app.Application) error {
			config := app.Config{Title: "Deskitty geometry acceptance", Width: 600, Height: 450, MinWidth: 460, MinHeight: 420, Origin: &gfx.Point{X: 120, Y: 100}, Paint: func(*gfx.Canvas, gfx.Size) {}}
			state.Configure(&config)
			window, err := application.OpenWindow(config, new(gfx.Canvas))
			if err != nil {
				return err
			}
			if pass == 0 {
				application.PostAfter(300*time.Millisecond, func() { _ = window.SetSize(targetWidth, targetHeight) })
			}
			application.PostAfter(time.Second, func() {
				got, _ = window.Frame()
				maximized = window.Maximized()
				application.Quit()
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := state.Save(); err != nil {
			t.Fatal(err)
		}
		t.Logf("pass=%d actual=%+v saved=%+v maximized=%v", pass, got, state.geometry, maximized)
		if pass == 0 {
			original = got
		}
		if pass == 1 {
			if math.Abs(float64(got.X-original.X)) > 3 || math.Abs(float64(got.Y-original.Y)) > 3 || got.Width != original.Width || got.Height != original.Height {
				t.Fatalf("restart changed geometry: original=%+v restored=%+v", original, got)
			}
		}
		if pass >= 2 && (!maximized || state.geometry.Width != targetWidth || state.geometry.Height != targetHeight) {
			t.Fatal("maximize must retain restored floating size")
		}
	}
}

func TestWorkspaceWorkArea(t *testing.T) {
	areas := []uint32{0, 40, 1920, 1040, 0, 0, 1920, 1020}
	for i, want := range []gfx.Rect{
		{Y: 40, Width: 1920, Height: 1040},
		{Width: 1920, Height: 1020},
	} {
		if got := workspaceWorkArea(areas, i+1); got != want {
			t.Errorf("workspace %d: got %+v, want %+v", i+1, got, want)
		}
	}
}
