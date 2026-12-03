package main

import (
	"fmt"
	"unsafe"
)

type x11ClientEvent struct {
	response, format    uint8
	sequence            uint16
	window, messageType uint32
	data                [5]uint32
}

func (x *wallpaperX11) checkWindowRequest(operation string, cookie uint32) error {
	if failure := x.check(x.conn, cookie); failure != nil {
		code := *(*byte)(unsafe.Add(failure, 1))
		x.free(failure)
		return fmt.Errorf("%s: X11 error %d", operation, code)
	}
	return nil
}

func (x *wallpaperX11) makeDesktopWindow(window uint32, rect desktopRect) error {
	if err := x.checkWindowRequest("unmap wallpaper window", x.unmapWindow(x.conn, window)); err != nil {
		return err
	}
	// 预览窗口已设置空输入区域。重新映射时让 KWin 接管合成与堆叠。
	value := uint32(0)
	if err := x.checkWindowRequest("manage wallpaper window", x.changeAttributes(x.conn, window, 1<<9, &value)); err != nil {
		return err
	}
	for _, property := range []struct {
		name   string
		values []string
	}{
		{"WM_PROTOCOLS", []string{"WM_DELETE_WINDOW"}},
		{"_NET_WM_WINDOW_TYPE", []string{"_NET_WM_WINDOW_TYPE_DESKTOP"}},
		{"_NET_WM_STATE", []string{"_NET_WM_STATE_BELOW", "_NET_WM_STATE_SKIP_TASKBAR", "_NET_WM_STATE_SKIP_PAGER", "_NET_WM_STATE_STICKY"}},
	} {
		atoms := make([]uint32, len(property.values))
		for i, name := range property.values {
			atoms[i] = x.internAtom(name, false)
		}
		prop := x.internAtom(property.name, false)
		if err := x.checkWindowRequest("set wallpaper window properties", x.changeProperty(x.conn, 0, window, prop, 4, 32, uint32(len(atoms)), &atoms[0])); err != nil {
			return err
		}
	}
	values := [...]uint32{uint32(rect.x), uint32(rect.y), uint32(rect.width), uint32(rect.height)}
	if err := x.checkWindowRequest("size wallpaper window", x.configure(x.conn, window, 15, &values[0])); err != nil {
		return err
	}
	return x.checkWindowRequest("map wallpaper window", x.mapWindow(x.conn, window))
}

func (x *wallpaperX11) managedOrder(window, host uint32) (mapped, below bool) {
	order := x.windowList(x.root, x.atom("_NET_CLIENT_LIST_STACKING"))
	for _, id := range order {
		if id == window {
			mapped = true
			break
		}
	}
	return mapped, windowBelow(order, window, host)
}

func (x *wallpaperX11) lowerDesktopWindow(window, host uint32) error {
	event := x11ClientEvent{response: 33, format: 32, window: window, messageType: x.internAtom("_NET_RESTACK_WINDOW", false)}
	event.data = [5]uint32{2, host, 1}
	const notifySubstructure = (1 << 19) | (1 << 20)
	return x.checkWindowRequest("restack managed wallpaper window", x.sendEvent(x.conn, 0, x.root, notifySubstructure, &event))
}
