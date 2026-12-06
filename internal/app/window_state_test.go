package app

import (
	"github.com/vivaui/viva/gfx"
	"math"
	"testing"

	"deskitty/internal/jsonfile"
)

func TestWindowGeometryCustomScale(t *testing.T) {
	offset, scale := windowLogicalOffset(11, 44, 1100, 1000)
	if math.Abs(float64(scale-1.1)) > 0.001 || math.Abs(float64(offset.Y-40)) > 0.001 {
		t.Fatalf("custom DPI must retain its actual ratio: %v %v", scale, offset)
	}
}

func TestWindowGeometryPersistence(t *testing.T) {
	state, err := openWindowState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	state.geometry = windowGeometry{X: 120, Y: 80, Width: 1000, Height: 720, Positioned: true, Maximized: true}
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	var restored windowGeometry
	if err := jsonfile.Read(state.path, &restored); err != nil {
		t.Fatal(err)
	}
	if restored != state.geometry {
		t.Fatalf("window geometry changed: %+v", restored)
	}
}

func TestWindowGeometryFitsCurrentScreen(t *testing.T) {
	previous := windowGeometry{X: 2100, Y: 500, Width: 1600, Height: 1100, Positioned: true, Maximized: true}
	restored := clampWindowGeometry(previous, gfx.Rect{X: 0, Y: 0, Width: 1366, Height: 728}, 460, 420)
	if restored.X != 0 || restored.Y != 0 || restored.Width != 1366 || restored.Height != 728 || !restored.Maximized {
		t.Fatalf("window must fit remaining monitor: %+v", restored)
	}
}

func TestWindowScaleTwoHundredPercentConversion(t *testing.T) {
	offset, scale := windowLogicalOffset(8, 80, 1600, 800)
	if scale != 2 || offset.X != 4 || offset.Y != 40 {
		t.Fatalf("wrong logical decoration: %+v scale=%v", offset, scale)
	}
	contentY := float32(140)
	restoredOrigin := contentY - offset.Y
	if restoredOrigin*scale+80 != contentY*scale {
		t.Fatal("restored content position must not drift at 200 percent")
	}
	physical := gfx.Rect{X: 1920, Y: 0, Width: 3840, Height: 2080}
	logical := windowLogicalRect(physical, scale)
	if logical != (gfx.Rect{X: 960, Y: 0, Width: 1920, Height: 1040}) {
		t.Fatalf("wrong logical monitor: %+v", logical)
	}
	saved := windowGeometry{X: 3000, Y: 600, Width: 1000, Height: 700, Scale: scale}
	adjusted := clampWindowGeometry(saved, logical, 460, 420)
	if adjusted.X != 1880 || adjusted.Y != 340 {
		t.Fatalf("wrong logical clamp: %+v", adjusted)
	}
}
