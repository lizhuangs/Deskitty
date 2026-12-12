package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/video"
)

var desktopWindowID atomic.Uint64
var desktopWorkers sync.WaitGroup

type desktopVideo struct {
	window              *app.Window
	player              *video.Player
	cleanup             func()
	x11                 *wallpaperX11
	monitor             string
	workspace           int
	rect                desktopRect
	title               string
	handle, host, frame uint32
	frames              uint64
	background          *desktopBackgroundLease
	stopLease           chan struct{}
	leaseDone           chan struct{}
	stopBackgroundPoll  func()
	backgroundChanged   atomic.Bool
	closed              bool
	pausedHidden        bool
	locked              atomic.Bool
}

func (s *desktopVideo) close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	if s.stopBackgroundPoll != nil {
		s.stopBackgroundPoll()
	}
	if s.stopLease != nil {
		close(s.stopLease)
	}
	if s.window != nil && !s.window.Closed() {
		s.window.Close()
	}
	if s.cleanup != nil {
		s.cleanup()
	}
	s.x11.disconnect(s.x11.conn)
}

func prepareDesktopVideo(path string) (*desktopPreparation, error) {
	if os.Getenv("XDG_SESSION_TYPE") != "x11" {
		return nil, errors.New("dynamic wallpaper requires a Deepin X11 session")
	}
	monitor, err := primaryMonitor()
	if err != nil {
		return nil, err
	}
	rect, err := readDesktopRect(runWallpaperBusctl)
	if err != nil {
		return nil, err
	}
	decoder, err := newFFmpegDecoder(path, 1920)
	if err != nil {
		return nil, err
	}
	return &desktopPreparation{
		// 解码器尚未启动，首个进程由 Viva 请求第一帧时创建。
		release: func() {},
		open: func(application *app.Application) (*desktopVideo, error) {
			return openPreparedDesktop(application, monitor, rect, decoder)
		},
	}, nil
}

func openPreparedDesktop(application *app.Application, monitor string, rect desktopRect, decoder *ffmpegDecoder) (*desktopVideo, error) {
	x, err := openWallpaperX11()
	if err != nil {
		return nil, err
	}
	s := &desktopVideo{x11: x, monitor: monitor, rect: rect}
	if err := s.prepare(); err != nil {
		s.close()
		return nil, err
	}
	player := video.NewDecoder(decoder)
	s.player = player
	s.cleanup = func() {
		retireDecoder(decoder.Close, application.Post, func() { player.Close() })
	}
	player.Fit(video.Cover)
	player.SetMuted(true)
	player.SetLoop(true)
	s.title = fmt.Sprintf("Deskitty wallpaper %d:%d", os.Getpid(), desktopWindowID.Add(1))
	return s.openWindow(application)
}

// 独立连接由后台任务持有，关闭窗口不会在 D-Bus 请求中途断开它。
func (s *desktopVideo) attachBackground(application *app.Application, done func(error)) {
	monitor, workspace, rect, host := s.monitor, s.workspace, s.rect, s.host
	s.acquireBackground(application.Post, func() (*desktopBackgroundLease, error) {
		x, err := openWallpaperX11()
		if err != nil {
			return nil, err
		}
		defer x.disconnect(x.conn)
		if x.currentWorkspace() != workspace {
			return nil, errors.New("X11 workspace changed while loading wallpaper")
		}
		return acquireDesktopBackground(monitor, workspace, rect, x, host)
	}, done)
}

func (s *desktopVideo) acquireBackground(post func(func()), acquire func() (*desktopBackgroundLease, error), done func(error)) {
	stop := make(chan struct{})
	s.stopLease = stop
	s.leaseDone = make(chan struct{})
	desktopWorkers.Go(func() {
		defer close(s.leaseDone)
		closed := errors.New("wallpaper window closed while loading")
		select {
		case <-stop:
			post(func() { done(closed) })
			return
		default:
		}
		lease, err := acquire()
		post(func() {
			if s.closed {
				done(closed)
				return
			}
			if err == nil {
				s.background = lease
				s.watchBackground()
			}
			done(err)
		})
		if lease != nil {
			<-stop
			if err := lease.release(); err != nil {
				log.Printf("Restore Deepin wallpaper: %v", err)
			}
		}
	})
}

func (s *desktopVideo) openWindow(application *app.Application) (*desktopVideo, error) {
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) { video.View(c, tr("动态壁纸"), s.player).Fill() }})
	page.SetApplication(application)
	// 固定版本的 Viva 将原生拖拽预览模式排在通知模式前。
	config := ui.Configure(page, app.Config{
		Title: s.title, Width: 1, Height: 1, WindowMode: app.WindowNotification - 1,
		OnClosed: s.close,
	})
	paint := config.Paint
	config.Paint = func(canvas *gfx.Canvas, size gfx.Size) {
		paint(canvas, size)
		for _, image := range canvas.Images() {
			if image.Texture != nil || (image.Bitmap.Width > 0 && image.Bitmap.Height > 0 && len(image.Bitmap.Pix) != 0) {
				s.frames++
				break
			}
		}
	}
	window, err := application.OpenWindow(config, new(gfx.Canvas))
	if err != nil {
		page.Close()
		s.close()
		return nil, err
	}
	s.window = window
	s.player.Play()
	return s, nil
}
