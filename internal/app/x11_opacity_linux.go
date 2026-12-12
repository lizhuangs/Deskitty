package app

import (
	"fmt"
	"slices"
	"strings"
)

const desktopOpacityProperty = "_NET_WM_WINDOW_OPACITY"

type desktopOpacityState struct {
	Window   uint32
	Original *uint32
	Applied  uint32
}

func (x *wallpaperX11) desktopOpacityState(window uint32) (desktopOpacityState, error) {
	if !x.isDDEDesktop(window) {
		return desktopOpacityState{}, fmt.Errorf("Deepin desktop window changed before playback")
	}
	// Deepin 的 KWin 在桌面 opacity 为 100% 时不显示透明背景下的窗口。
	const blendingOpacity = 4252017622 // 99%
	state := desktopOpacityState{Window: window}
	current := x.windowList(window, x.atom(desktopOpacityProperty))
	if len(current) == 1 {
		state.Original = &current[0]
		if current[0] == blendingOpacity {
			// KWin 重启等情况下，已有的 99% 属性可能尚未参与合成。
			// 写入不同值触发合成刷新，退出时由租约恢复原值。
			state.Applied = 4230542786 // 98.5%
			return state, nil
		}
		if current[0] < blendingOpacity {
			return state, nil
		}
	}
	state.Applied = blendingOpacity
	return state, nil
}

func (x *wallpaperX11) applyDesktopOpacity(state desktopOpacityState) error {
	if state.Applied == 0 {
		return nil
	}
	if !x.isDDEDesktop(state.Window) {
		return fmt.Errorf("Deepin desktop window changed before setting opacity")
	}
	current := x.windowList(state.Window, x.atom(desktopOpacityProperty))
	if state.Original == nil && len(current) != 0 ||
		state.Original != nil && (len(current) != 1 || current[0] != *state.Original) {
		return fmt.Errorf("Deepin desktop opacity changed while loading video")
	}
	return x.setDesktopOpacity(state.Window, state.Applied)
}

func restoreDesktopOpacity(state desktopOpacityState) error {
	if state.Applied == 0 {
		return nil
	}
	x, err := openWallpaperX11()
	if err != nil {
		return err
	}
	defer x.disconnect(x.conn)
	if !x.isDDEDesktop(state.Window) {
		return nil
	}
	property := x.atom(desktopOpacityProperty)
	current := x.windowList(state.Window, property)
	if len(current) != 1 || current[0] != state.Applied {
		return nil
	}
	if state.Original != nil {
		return x.setDesktopOpacity(state.Window, *state.Original)
	}
	return x.checkWindowRequest("restore Deepin desktop opacity", x.deleteProperty(x.conn, state.Window, property))
}

func (x *wallpaperX11) setDesktopOpacity(window, value uint32) error {
	property := x.internAtom(desktopOpacityProperty, false)
	return x.checkWindowRequest("set Deepin desktop opacity", x.changeProperty(x.conn, 0, window, property, 6, 32, 1, &value))
}

func (x *wallpaperX11) isDDEDesktop(window uint32) bool {
	_, class := x.property(window, 67) // XA_WM_CLASS
	return slices.Contains(strings.Split(string(class), "\x00"), "dde-shell/desktop")
}
