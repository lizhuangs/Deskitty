package app

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	threadDesktop    = user32.NewProc("GetThreadDesktop")
	userObjectInfo   = user32.NewProc("GetUserObjectInformationW")
	monitorForWindow = user32.NewProc("MonitorFromWindow")
	workAreaInfo     = user32.NewProc("GetMonitorInfoW")
	isMinimized      = user32.NewProc("IsIconic")
	layerAttributes  = user32.NewProc("GetLayeredWindowAttributes")
	visitCoverWindow = windows.NewCallback(checkCoverWindow)
)

type coverScan struct {
	work    monitorRect
	host    uintptr
	covered bool
}

func coversWorkArea(frame, work monitorRect) bool {
	return work.right > work.left && work.bottom > work.top &&
		frame.left <= work.left && frame.top <= work.top &&
		frame.right >= work.right && frame.bottom >= work.bottom
}

func desktopInactive() bool {
	desktop, _, _ := threadDesktop.Call(uintptr(windows.GetCurrentThreadId()))
	var input, needed uint32
	// UOI_IO：锁屏或进入安全桌面后，应用所在桌面不再接收输入。
	ok, _, _ := userObjectInfo.Call(desktop, 6, uintptr(unsafe.Pointer(&input)), 4, uintptr(unsafe.Pointer(&needed)))
	return ok != 0 && input == 0
}

func wallpaperHidden(window, host uintptr, pauseWhenCovered bool) bool {
	return shouldPauseWallpaper(desktopInactive(), pauseWhenCovered, func() bool {
		return wallpaperMonitorCovered(window, host)
	})
}

func shouldPauseWallpaper(desktopInactive, pauseWhenCovered bool, covered func() bool) bool {
	return desktopInactive || pauseWhenCovered && covered()
}

func wallpaperMonitorCovered(window, host uintptr) bool {
	monitor, _, _ := monitorForWindow.Call(window, 0)
	var info struct {
		size         uint32
		bounds, work monitorRect
		flags        uint32
	}
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, _ := workAreaInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return false
	}
	scan := coverScan{work: info.work, host: host}
	windows.EnumWindows(visitCoverWindow, unsafe.Pointer(&scan))
	return scan.covered
}

func opaqueLayer(flags uint32, alpha byte) bool {
	// 仅接受全局不透明且未设置透明色键的分层窗口。
	const layerAlpha = 2
	return flags == layerAlpha && alpha == 255
}

func checkCoverWindow(hwnd uintptr, scan *coverScan) uintptr {
	if hwnd == scan.host {
		return 0
	}
	visible, _, _ := windowVisible.Call(hwnd)
	minimized, _, _ := isMinimized.Call(hwnd)
	if visible == 0 || minimized != 0 {
		return 1
	}
	var name [256]uint16
	n, err := windows.GetClassName(windows.HWND(hwnd), &name[0], int32(len(name)))
	if err != nil {
		return 1
	}
	switch windows.UTF16ToString(name[:n]) {
	case "WorkerW", "Progman":
		// 显示桌面时，图标层下方的窗口不能遮挡壁纸。
		if classWindow(hwnd, 0, "SHELLDLL_DefView") != 0 {
			return 0
		}
		return 1
	case "Shell_TrayWnd", "Shell_SecondaryTrayWnd":
		return 1
	}
	var cloaked uint32
	if windows.DwmGetWindowAttribute(windows.HWND(hwnd), 14, unsafe.Pointer(&cloaked), 4) != nil || cloaked != 0 {
		return 1
	}
	var frame monitorRect
	if windows.DwmGetWindowAttribute(windows.HWND(hwnd), 9, unsafe.Pointer(&frame), uint32(unsafe.Sizeof(frame))) != nil || !coversWorkArea(frame, scan.work) {
		return 1
	}
	style, _, _ := getWindowLong.Call(hwnd, extendedStyle)
	if style&0x80000 != 0 { // WS_EX_LAYERED
		var alpha byte
		var flags uint32
		ok, _, _ := layerAttributes.Call(hwnd, 0, uintptr(unsafe.Pointer(&alpha)), uintptr(unsafe.Pointer(&flags)))
		if ok == 0 || !opaqueLayer(flags, alpha) {
			return 1
		}
	} else if style&0x20 != 0 { // WS_EX_TRANSPARENT
		return 1
	}
	scan.covered = true
	return 0
}
