package app

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
	"unsafe"
)

func (g *gallery) desktopInactive() bool { return g.dynamic != nil && g.dynamic.locked.Load() }

func (s *desktopVideo) pollSessionLock(ctx context.Context) {
	session := os.Getenv("XDG_SESSION_ID")
	if session == "" {
		session = "auto"
	}
	query, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	out, err := exec.CommandContext(query, "loginctl", "show-session", session, "--property=LockedHint", "--value").Output()
	if ctx.Err() == nil && err == nil {
		s.locked.Store(strings.TrimSpace(string(out)) == "yes")
	}
}

func (g *gallery) updatePlaybackVisibility(s *desktopVideo) {
	pauseWhenCovered := g.library == nil || !g.library.Settings().Wallpaper.KeepPlayingWhenCovered
	hidden := s.locked.Load() || pauseWhenCovered && s.covered()
	if hidden == s.pausedHidden {
		return
	}
	s.pausedHidden = hidden
	if hidden {
		s.player.Pause()
	} else {
		s.player.Play()
	}
}

func (s *desktopVideo) covered() bool {
	x := s.x11
	if workspace := x.currentWorkspace(); workspace != 0 && workspace != s.workspace {
		return true
	}
	showing := x.windowList(x.root, x.atom("_NET_SHOWING_DESKTOP"))
	if len(showing) > 0 && showing[0] != 0 {
		return false
	}
	state := x.atom("_NET_WM_STATE")
	full := x.atom("_NET_WM_STATE_FULLSCREEN")
	horizontal := x.atom("_NET_WM_STATE_MAXIMIZED_HORZ")
	vertical := x.atom("_NET_WM_STATE_MAXIMIZED_VERT")
	for _, id := range x.windowList(x.root, x.atom("_NET_CLIENT_LIST_STACKING")) {
		if id == s.host || id == s.handle {
			continue
		}
		flags := x.windowList(id, state)
		if !blockingWindowState(flags, full, horizontal, vertical) {
			continue
		}
		if visible, _ := x.windowFlags(id); visible && x.containsMonitorCenter(id, s.rect) {
			return true
		}
	}
	return false
}

func blockingWindowState(flags []uint32, full, horizontal, vertical uint32) bool {
	return slices.Contains(flags, full) || slices.Contains(flags, horizontal) && slices.Contains(flags, vertical)
}

func (x *wallpaperX11) containsMonitorCenter(id uint32, rect desktopRect) bool {
	// 窗口管理器可能重新挂载客户窗口，将主屏中心换算到客户区坐标。
	cookie := x.translate(x.conn, x.root, id, int16(rect.x+rect.width/2), int16(rect.y+rect.height/2))
	reply := x.translateReply(x.conn, cookie, nil)
	if reply == nil {
		return false
	}
	defer x.free(reply)
	px := *(*int16)(unsafe.Add(reply, 12))
	py := *(*int16)(unsafe.Add(reply, 14))
	request, response := loadWindowGeometry()
	if request == nil {
		return false
	}
	geometry := response(x.conn, request(x.conn, id), nil)
	if geometry == nil {
		return false
	}
	defer x.free(geometry)
	width := *(*uint16)(unsafe.Add(geometry, 16))
	height := *(*uint16)(unsafe.Add(geometry, 18))
	return px >= 0 && py >= 0 && uint16(px) < width && uint16(py) < height
}
