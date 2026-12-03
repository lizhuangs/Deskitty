package main

import (
	"fmt"
	"unsafe"

	"github.com/vivaui/viva/gfx"
)

type nativeTestButton struct {
	response, detail               uint8
	sequence                       uint16
	timestamp, root, window, child uint32
	rootX, rootY, eventX, eventY   int16
	state                          uint16
	sameScreen, pad                uint8
}

func nativeTestWindow(x *wallpaperX11, title string) uint32 {
	for _, window := range x.windowList(x.root, x.atom("_NET_CLIENT_LIST_STACKING")) {
		_, name := x.property(window, x.atom("_NET_WM_NAME"))
		if string(name) == title {
			return window
		}
	}
	return 0
}

func nativeTestClick(x *wallpaperX11, window uint32, canvas *gfx.Canvas, label string) error {
	if window == 0 {
		return fmt.Errorf("main window not found")
	}
	for _, hit := range canvas.Hits() {
		if hit.Label != label || hit.IsLabel || hit.Backdrop || hit.ID.IsZero() {
			continue
		}
		bounds := hit.Bounds
		event := nativeTestButton{detail: 1, root: x.root, window: window, sameScreen: 1,
			eventX: int16(bounds.X + bounds.Width/2), eventY: int16(bounds.Y + bounds.Height/2)}
		for _, kind := range []uint8{4, 5} {
			event.response = kind
			if kind == 5 {
				event.state = 1 << 8
			}
			if err := x.checkWindowRequest("send gallery button event", x.sendEvent(x.conn, 0, window, 1<<(kind-2), (*x11ClientEvent)(unsafe.Pointer(&event)))); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("button %q not found", label)
}
