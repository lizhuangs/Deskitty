package app

import (
	"context"
	"encoding/binary"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/vivaui/viva/gfx"
)

func windowFrameOffset(title string, frame gfx.Rect) (gfx.Point, float32, bool) {
	x, err := openWallpaperX11()
	if err != nil {
		return gfx.Point{}, 0, false
	}
	defer x.disconnect(x.conn)
	for _, id := range x.windowList(x.root, x.atom("_NET_CLIENT_LIST")) {
		_, name := x.property(id, x.atom("_NET_WM_NAME"))
		if string(name) != title {
			continue
		}
		_, data := x.property(id, x.atom("_NET_FRAME_EXTENTS"))
		if len(data) >= 16 {
			physicalWidth := nativeWindowPixelWidth(x, id)
			offset, scale := windowLogicalOffset(float32(binary.LittleEndian.Uint32(data)), float32(binary.LittleEndian.Uint32(data[8:])), physicalWidth, frame.Width)
			return offset, scale, scale > 0
		}
	}
	return gfx.Point{}, 0, false
}

func windowWorkArea(saved windowGeometry) gfx.Rect {
	scale := currentWindowScale()
	if scale <= 0 {
		return gfx.Rect{}
	}

	var work gfx.Rect
	if x, err := openWallpaperX11(); err == nil {
		defer x.disconnect(x.conn)
		work = workspaceWorkArea(x.windowList(x.root, x.atom("_NET_WORKAREA")), x.currentWorkspace())
	}
	// RandR 给出逐屏矩形，拔掉副屏后将旧窗口放回最近的可用屏幕。
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "xrandr", "--listactivemonitors").Output()
	if err != nil {
		return windowLogicalRect(work, scale)
	}
	pattern := regexp.MustCompile(`(\d+)/(?:\d+)x(\d+)/(?:\d+)([+-]\d+)([+-]\d+)`)
	var best gfx.Rect
	bestDistance := float64(1e30)
	for _, line := range strings.Split(string(output), "\n") {
		parts := pattern.FindStringSubmatch(line)
		if len(parts) != 5 {
			continue
		}
		values := [4]int{}
		for i := range values {
			values[i], _ = strconv.Atoi(parts[i+1])
		}
		monitor := gfx.Rect{X: float32(values[2]), Y: float32(values[3]), Width: float32(values[0]), Height: float32(values[1])}
		cx, cy := (saved.X+float32(saved.Width)/2)*scale, (saved.Y+float32(saved.Height)/2)*scale
		dx := float64(cx - max(monitor.X, min(cx, monitor.X+monitor.Width)))
		dy := float64(cy - max(monitor.Y, min(cy, monitor.Y+monitor.Height)))
		if distance := dx*dx + dy*dy; distance < bestDistance {
			best, bestDistance = monitor, distance
		}
	}
	if best.Width == 0 {
		return windowLogicalRect(work, scale)
	}
	if work.Width > 0 && work.Height > 0 {
		right, bottom := min(best.X+best.Width, work.X+work.Width), min(best.Y+best.Height, work.Y+work.Height)
		best.X, best.Y = max(best.X, work.X), max(best.Y, work.Y)
		best.Width, best.Height = right-best.X, bottom-best.Y
	}
	// 预留系统装饰边缘，使标题栏和底边都能留在工作区内。
	best.Width = max(1, best.Width-16)
	best.Height = max(1, best.Height-48)
	return windowLogicalRect(best, scale)
}

func workspaceWorkArea(areas []uint32, workspace int) gfx.Rect {
	// Deepin 工作区编号从 1 开始，X11 每个工作区依次存储四个值。
	offset := (workspace - 1) * 4
	if offset < 0 || offset+4 > len(areas) {
		return gfx.Rect{}
	}
	values := areas[offset:]
	return gfx.Rect{
		X: float32(int32(values[0])), Y: float32(int32(values[1])),
		Width: float32(values[2]), Height: float32(values[3]),
	}
}
