package app

import "testing"

func TestDisplayLayout(t *testing.T) {
	layout := displayLayout()
	if len(layout) == 0 {
		t.Skip("no interactive display")
	}
	for _, rect := range layout {
		if rect.left >= rect.right || rect.top >= rect.bottom {
			t.Fatalf("invalid monitor bounds: %+v", rect)
		}
	}
}

func TestIndependentDisplayPause(t *testing.T) {
	game := monitorRect{0, 0, 1920, 1080}
	for _, work := range []monitorRect{{0, 0, 1920, 1040}, {-1920, 0, 0, 1040}} {
		covered := func() bool { return coversWorkArea(game, work) }
		if shouldPauseWallpaper(false, true, covered) != (work.left == 0) || !shouldPauseWallpaper(true, false, covered) {
			t.Fatalf("incorrect playback policy for display %+v", work)
		}
	}
}

func TestOpaqueLayer(t *testing.T) {
	if !opaqueLayer(2, 255) || opaqueLayer(2, 254) || opaqueLayer(3, 255) || opaqueLayer(0, 255) {
		t.Fatal("only a fully opaque alpha layer without a color key should block playback")
	}
}

func TestWallpaperPausePolicy(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		locked, enabled, covered, pause bool
	}{
		{"lock overrides disabled switch", true, false, false, true},
		{"lock with switch enabled", true, true, false, true},
		{"unlock to desktop", false, true, false, false},
		{"unlock to game", false, true, true, true},
		{"disable while covered", false, false, true, false},
	} {
		called := false
		got := shouldPauseWallpaper(tc.locked, tc.enabled, func() bool {
			called = true
			return tc.covered
		})
		if got != tc.pause || called != (!tc.locked && tc.enabled) {
			t.Errorf("%s: paused=%t, checked windows=%t", tc.name, got, called)
		}
	}
}

func TestCoversWorkArea(t *testing.T) {
	work := monitorRect{-1920, 0, 0, 1040}
	for _, tc := range []struct {
		name  string
		frame monitorRect
		want  bool
	}{
		{"maximized", work, true},
		{"fullscreen", monitorRect{-1920, 0, 0, 1080}, true},
		{"other monitor", monitorRect{0, 0, 1920, 1080}, false},
		{"partially exposed", monitorRect{-1919, 0, 0, 1040}, false},
	} {
		if got := coversWorkArea(tc.frame, work); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
