package main

import (
	"os"
	"strconv"
	"unsafe"

	"github.com/vivaui/viva/gfx"
	"golang.org/x/sys/windows"
)

type stateNativeRect struct{ left, top, right, bottom int32 }

func windowFrameOffset(title string, frame gfx.Rect) (gfx.Point, float32, bool) {
	name, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return gfx.Point{}, 0, false
	}
	window, _, _ := user32.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(name)))
	var bounds stateNativeRect
	ok, _, _ := user32.NewProc("GetClientRect").Call(window, uintptr(unsafe.Pointer(&bounds)))
	if ok == 0 {
		return gfx.Point{}, 0, false
	}
	offset, scale := windowLogicalOffset(0, 0, float32(bounds.right-bounds.left), frame.Width)
	return offset, scale, scale > 0
}

func windowWorkArea(saved windowGeometry) gfx.Rect {
	type monitorInfo struct {
		size          uint32
		monitor, work stateNativeRect
		flags         uint32
	}
	// 旧比例仅用于定位原来的物理屏幕，工作区换算使用目标屏幕当前 DPI。
	previousScale := max(1, saved.Scale)
	bounds := stateNativeRect{int32(saved.X * previousScale), int32(saved.Y * previousScale), int32((saved.X + float32(saved.Width)) * previousScale), int32((saved.Y + float32(saved.Height)) * previousScale)}
	monitor, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&bounds)), 2)
	info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return gfx.Rect{}
	}
	scale := float32(0)
	if value, err := strconv.ParseFloat(os.Getenv("VIVA_SCALE"), 32); err == nil && value > 0 {
		scale = snapWindowScale(float32(value))
	}
	if scale == 0 {
		getDPI := windows.NewLazySystemDLL("shcore.dll").NewProc("GetDpiForMonitor")
		if getDPI.Find() != nil {
			return gfx.Rect{}
		}
		var x, y uint32
		result, _, _ := getDPI.Call(monitor, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)))
		if result != 0 || x == 0 {
			return gfx.Rect{}
		}
		scale = float32(x) / 96
	}
	physical := gfx.Rect{X: float32(info.work.left), Y: float32(info.work.top), Width: float32(info.work.right - info.work.left), Height: float32(info.work.bottom-info.work.top) - 40*scale}
	return windowLogicalRect(physical, scale)
}
