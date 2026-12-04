package app

import (
	"math"
	"os"
	"path/filepath"
	"sync"

	"deskitty/internal/jsonfile"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

type windowGeometry struct {
	Theme      windowTheme `json:"theme,omitempty"`
	Scale      float32     `json:"scale,omitempty"`
	X          float32     `json:"x"`
	Y          float32     `json:"y"`
	Width      int         `json:"width"`
	Height     int         `json:"height"`
	Positioned bool        `json:"positioned"`
	Maximized  bool        `json:"maximized"`
}

type windowState struct {
	mu          sync.Mutex
	path        string
	geometry    windowGeometry
	offset      gfx.Point
	offsetKnown bool
}

func openWindowState(configDir string) (*windowState, error) {
	if configDir == "" {
		root, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		configDir = filepath.Join(root, "Deskitty")
	}
	state := &windowState{path: filepath.Join(configDir, "window.json")}
	err := jsonfile.Read(state.path, &state.geometry)
	return state, err
}

func (state *windowState) Configure(config *app.Config) {
	state.mu.Lock()
	saved := state.geometry
	if saved.Width > 0 && saved.Height > 0 {
		saved = clampWindowGeometry(saved, windowWorkArea(saved), config.MinWidth, config.MinHeight)
		config.Width, config.Height = saved.Width, saved.Height
		if saved.Positioned {
			config.Origin = &gfx.Point{X: saved.X, Y: saved.Y}
		}
		config.Maximized = saved.Maximized
	} else {
		saved.Width, saved.Height = config.Width, config.Height
	}
	state.geometry = saved
	state.mu.Unlock()
	onFrame, onMaximize, title := config.OnFrameChange, config.OnMaximize, config.Title
	config.OnFrameChange = func(frame gfx.Rect) {
		state.mu.Lock()
		offset, scale, known := windowFrameOffset(title, frame)
		if known {
			state.offset, state.offsetKnown = offset, true
			state.geometry.Scale = scale
		}
		if frame.Width > 0 && frame.Height > 0 {
			state.geometry.X, state.geometry.Y = frame.X-state.offset.X, frame.Y-state.offset.Y
			state.geometry.Width, state.geometry.Height = int(math.Round(float64(frame.Width))), int(math.Round(float64(frame.Height)))
			state.geometry.Positioned = true
		}
		state.mu.Unlock()
		if onFrame != nil {
			onFrame(frame)
		}
	}
	config.OnMaximize = func(maximized bool) {
		state.mu.Lock()
		state.geometry.Maximized = maximized
		state.mu.Unlock()
		if onMaximize != nil {
			onMaximize(maximized)
		}
	}
}

// 在应用事件循环退出后调用，保证最后一次窗口状态落盘且不阻塞交互。
func (state *windowState) Save() error {
	state.mu.Lock()
	snapshot := state.geometry
	state.mu.Unlock()
	return jsonfile.Write(state.path, snapshot)
}

func clampWindowGeometry(saved windowGeometry, work gfx.Rect, minWidth, minHeight int) windowGeometry {
	saved.Width = max(minWidth, min(saved.Width, 65535))
	saved.Height = max(minHeight, min(saved.Height, 65535))
	if work.Width <= 0 || work.Height <= 0 {
		return saved
	}
	saved.Width = min(saved.Width, int(work.Width))
	saved.Height = min(saved.Height, int(work.Height))
	saved.X = max(work.X, min(saved.X, work.X+work.Width-float32(saved.Width)))
	saved.Y = max(work.Y, min(saved.Y, work.Y+work.Height-float32(saved.Height)))
	return saved
}

func windowLogicalRect(physical gfx.Rect, scale float32) gfx.Rect {
	if scale <= 0 {
		return gfx.Rect{}
	}
	return gfx.Rect{X: physical.X / scale, Y: physical.Y / scale, Width: physical.Width / scale, Height: physical.Height / scale}
}

func windowLogicalOffset(x, y, physicalWidth, logicalWidth float32) (gfx.Point, float32) {
	if logicalWidth <= 0 || physicalWidth <= 0 {
		return gfx.Point{}, 0
	}
	scale := physicalWidth / logicalWidth
	if scale < 1 {
		scale = 1
	}
	return gfx.Point{X: x / scale, Y: y / scale}, scale
}

func snapWindowScale(scale float32) float32 {
	if math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) {
		return 0
	}
	return float32(min(8, max(1, math.Round(float64(scale)*4)/4)))
}
