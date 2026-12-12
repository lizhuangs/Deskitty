package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/video"
	"golang.org/x/sys/windows"
)

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	findWindow      = user32.NewProc("FindWindowW")
	findWindowEx    = user32.NewProc("FindWindowExW")
	getParent       = user32.NewProc("GetParent")
	setParent       = user32.NewProc("SetParent")
	getWindowLong   = user32.NewProc("GetWindowLongPtrW")
	setWindowLong   = user32.NewProc("SetWindowLongPtrW")
	getClientRect   = user32.NewProc("GetClientRect")
	screenToClient  = user32.NewProc("ScreenToClient")
	setWindowPos    = user32.NewProc("SetWindowPos")
	getMetric       = user32.NewProc("GetSystemMetrics")
	windowProcess   = user32.NewProc("GetWindowThreadProcessId")
	windowVisible   = user32.NewProc("IsWindowVisible")
	sendTimeout     = user32.NewProc("SendMessageTimeoutW")
	desktopWindowID atomic.Uint64
	enumDisplays    = user32.NewProc("EnumDisplayMonitors")
	collectDisplay  = windows.NewCallback(func(_, _ uintptr, rect *monitorRect, monitors *[]monitorRect) uintptr {
		*monitors = append(*monitors, *rect)
		return 1
	})
)

const (
	windowStyle   = ^uintptr(15) // GWL_STYLE = -16
	extendedStyle = ^uintptr(19) // GWL_EXSTYLE = -20
)

func namedWindow(class, title string) uintptr {
	value, _ := windows.UTF16PtrFromString(title)
	var name *uint16
	if class != "" {
		name, _ = windows.UTF16PtrFromString(class)
	}
	var ptr *uint16
	if title != "" {
		ptr = value
	}
	result, _, _ := findWindow.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(ptr)))
	return result
}

func classWindow(parent, after uintptr, class string) uintptr {
	wide, _ := windows.UTF16PtrFromString(class)
	result, _, _ := findWindowEx.Call(parent, after, uintptr(unsafe.Pointer(wide)), 0)
	return result
}

func processOf(window uintptr) uint32 {
	var process uint32
	windowProcess.Call(window, uintptr(unsafe.Pointer(&process)))
	return process
}

func parentOf(window uintptr) uintptr {
	parent, _, _ := getParent.Call(window)
	return parent
}

type nativePoint struct{ x, y int32 }

func primaryArea(host uintptr) (nativePoint, uintptr, uintptr, bool) {
	var bounds monitorRect
	var origin nativePoint
	w, _, _ := getMetric.Call(0)
	h, _, _ := getMetric.Call(1)
	ok, _, _ := getClientRect.Call(host, uintptr(unsafe.Pointer(&bounds)))
	mapped, _, _ := screenToClient.Call(host, uintptr(unsafe.Pointer(&origin)))
	valid := ok != 0 && mapped != 0 && origin.x >= 0 && origin.y >= 0 && w > 0 && h > 0 &&
		int64(origin.x)+int64(w) <= int64(bounds.right) && int64(origin.y)+int64(h) <= int64(bounds.bottom)
	return origin, w, h, valid
}

func workerAfter(parent, icons uintptr, process uint32) uintptr {
	for after := icons; ; {
		worker := classWindow(parent, after, "WorkerW")
		if worker == 0 {
			return 0
		}
		visible, _, _ := windowVisible.Call(worker)
		_, _, _, coversPrimary := primaryArea(worker)
		if visible != 0 && coversPrimary && processOf(worker) == process && classWindow(worker, 0, "SHELLDLL_DefView") == 0 {
			return worker
		}
		after = worker
	}
}

func findDesktopHost() uintptr {
	progman := namedWindow("Progman", "")
	if progman == 0 {
		return 0
	}
	process := processOf(progman)
	if icons := classWindow(progman, 0, "SHELLDLL_DefView"); icons != 0 {
		if worker := workerAfter(progman, icons, process); worker != 0 {
			return worker
		}
		return workerAfter(0, progman, process)
	}
	for worker := classWindow(0, 0, "WorkerW"); worker != 0; worker = classWindow(0, worker, "WorkerW") {
		if processOf(worker) == process && classWindow(worker, 0, "SHELLDLL_DefView") != 0 {
			return workerAfter(0, worker, process)
		}
	}
	return 0
}

func desktopHost() uintptr {
	if host := findDesktopHost(); host != 0 {
		return host
	}
	if progman := namedWindow("Progman", ""); progman != 0 {
		// 仅在布局尚无背景 WorkerW 时尝试请求 Explorer 创建它。
		sendTimeout.Call(progman, 0x052c, 0, 0, 2, 500, 0)
	}
	return findDesktopHost()
}

func displayLayout() []monitorRect {
	var monitors []monitorRect
	ok, _, _ := enumDisplays.Call(0, 0, collectDisplay, uintptr(unsafe.Pointer(&monitors)))
	if ok == 0 {
		return nil
	}
	slices.SortFunc(monitors, func(a, b monitorRect) int {
		if a.left != b.left {
			return int(a.left) - int(b.left)
		}
		return int(a.top) - int(b.top)
	})
	return slices.Compact(monitors)
}

func attachDesktopWindow(window, host uintptr, rect monitorRect) error {
	origin := nativePoint{rect.left, rect.top}
	width, height := uintptr(rect.right-rect.left), uintptr(rect.bottom-rect.top)
	ok, _, _ := screenToClient.Call(host, uintptr(unsafe.Pointer(&origin)))
	if ok == 0 || processOf(window) != uint32(os.Getpid()) || processOf(host) == 0 {
		return errors.New("invalid desktop host or playback window")
	}
	style, _, _ := getWindowLong.Call(window, windowStyle)
	extended, _, _ := getWindowLong.Call(window, extendedStyle)
	// Win32 的置顶状态需要通过 SetWindowPos 改变，直接写扩展样式无法清除它。
	if ok, _, err := setWindowPos.Call(window, ^uintptr(1), 0, 0, 0, 0, 0x13); ok == 0 {
		return fmt.Errorf("clear wallpaper window topmost status: %w", err)
	}
	// WS_CHILD + WS_DISABLED，去掉 WS_POPUP、WS_EX_TOPMOST 和 WS_EX_APPWINDOW。
	setWindowLong.Call(window, windowStyle, (style&^0x80000000)|0x48000000)
	setWindowLong.Call(window, extendedStyle, (extended&^0x00040008)|0x080000a0)
	setParent.Call(window, host)
	if parentOf(window) != host {
		return errors.New("SetParent did not attach to the desktop host")
	}
	// SWP_NOACTIVATE | SWP_FRAMECHANGED | SWP_SHOWWINDOW。
	if ok, _, err := setWindowPos.Call(window, 0, uintptr(origin.x), uintptr(origin.y), width, height, 0x70); ok == 0 {
		return fmt.Errorf("SetWindowPos: %w", err)
	}
	return nil
}

type desktopVideo struct {
	layout          []monitorRect
	rect            monitorRect
	secondary       []*desktopVideo
	window          *app.Window
	player          *video.Player
	handle, host    uintptr
	frames          uint64
	pausedHidden    bool
	closing, closed bool
	retired         func()
}

func (session *desktopVideo) close() {
	if session == nil {
		return
	}
	for _, output := range session.secondary {
		output.close()
	}
	if session.closing || session.closed {
		return
	}
	session.closing = true
	session.retired = retiringDesktopVideos.begin()
	session.window.Close()
}

func (session *desktopVideo) healthy() bool {
	if session == nil || !slices.Equal(session.layout, displayLayout()) {
		return false
	}
	for _, output := range session.secondary {
		if !output.outputHealthy() {
			return false
		}
	}
	return session.outputHealthy()
}

func (session *desktopVideo) outputHealthy() bool {
	if session == nil || session.window.Closed() || parentOf(session.handle) != session.host ||
		processOf(session.handle) != uint32(os.Getpid()) || session.player.Err() != nil {
		return false
	}
	visible, _, _ := windowVisible.Call(session.host)
	return visible != 0
}

func (g *gallery) updatePlaybackVisibility(session *desktopVideo) {
	pauseWhenCovered := g.library == nil || !g.library.Settings().Wallpaper.KeepPlayingWhenCovered
	locked := g.desktopInactive()
	session.updateVisibility(locked, pauseWhenCovered)
	for _, output := range session.secondary {
		output.updateVisibility(locked, pauseWhenCovered)
	}
}

func (session *desktopVideo) updateVisibility(locked, pauseWhenCovered bool) {
	hidden := shouldPauseWallpaper(locked, pauseWhenCovered, func() bool {
		return wallpaperMonitorCovered(session.handle, session.host)
	})
	if hidden != session.pausedHidden {
		if hidden {
			session.player.Pause()
		} else {
			session.player.Play()
		}
		session.pausedHidden = hidden
	}
}

func openDesktopVideo(application *app.Application, path string) (*desktopVideo, error) {
	host := desktopHost()
	if host == 0 {
		return nil, errors.New("Explorer background WorkerW was not found")
	}
	layout := displayLayout()
	if len(layout) == 0 {
		return nil, errors.New("no desktop displays found")
	}
	var session *desktopVideo
	for _, rect := range layout {
		output, err := openVideoOutput(application, path, host, rect)
		if err != nil {
			session.close()
			return nil, err
		}
		if session == nil {
			session = output
			session.layout = layout
		} else {
			session.secondary = append(session.secondary, output)
		}
	}
	return session, nil
}

func openVideoOutput(application *app.Application, path string, host uintptr, rect monitorRect) (*desktopVideo, error) {
	recordMemoryDiagnostic("video_open_begin", map[string]any{"file": filepath.Base(path)})
	player, err := video.Open(path)
	if err != nil {
		recordMemoryDiagnostic("video_open_failed", map[string]any{"error": err.Error()})
		return nil, err
	}
	session := &desktopVideo{player: player, host: host, rect: rect}
	activeDesktopVideoPlayers.Add(1)
	closePlayer := sync.OnceFunc(func() {
		player.Close()
		activeDesktopVideoPlayers.Add(-1)
	})
	player.Fit(video.Cover)
	player.SetMuted(true)
	player.SetLoop(true)
	title := fmt.Sprintf("Deskitty wallpaper %d:%d", os.Getpid(), desktopWindowID.Add(1))
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) { video.View(c, tr("动态壁纸"), player).Fill() }})
	page.SetApplication(application)
	config := ui.Configure(page, app.Config{
		Title: title, Width: 1, Height: 1, WindowMode: app.WindowNotification,
		OnClosed: func() {
			closePlayer()
			session.closed = true
			recordMemoryDiagnostic("video_closed", map[string]any{"session": title})
			if session.retired != nil {
				session.retired()
				session.retired = nil
			}
		},
	})
	paint := config.Paint
	config.Paint = func(canvas *gfx.Canvas, size gfx.Size) {
		paint(canvas, size)
		for _, image := range canvas.Images() {
			if image.Texture != nil {
				session.frames++
				break
			}
		}
	}
	window, err := application.OpenWindow(config, new(gfx.Canvas))
	if err != nil {
		page.Close()
		closePlayer()
		return nil, err
	}
	session.window = window
	session.handle = namedWindow("", title)
	if session.handle == 0 {
		session.close()
		return nil, errors.New("wallpaper playback window was not found")
	}
	player.Play()
	return session, nil
}

func (session *desktopVideo) waitAndAttach(application *app.Application, done func(error)) {
	outputs := append([]*desktopVideo{session}, session.secondary...)
	deadline := time.Now().Add(8 * time.Second)
	var check func()
	check = func() {
		session := outputs[0]
		switch {
		case session.window.Closed():
			done(errors.New("wallpaper window closed while loading"))
		case session.player.Err() != nil:
			done(session.player.Err())
		case session.frames != 0 && session.player.State() == video.Ready:
			width, height := session.player.Size()
			recordMemoryDiagnostic("video_ready", map[string]any{"handle": session.handle, "width": width, "height": height})
			err := attachDesktopWindow(session.handle, session.host, session.rect)
			outputs = outputs[1:]
			if err != nil || len(outputs) == 0 {
				done(err)
				return
			}
			check()
		case time.Now().After(deadline):
			done(errors.New("video did not start within 8 seconds"))
		default:
			application.PostAfter(80*time.Millisecond, check)
		}
	}
	check()
}
