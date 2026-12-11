package app

import "testing"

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
