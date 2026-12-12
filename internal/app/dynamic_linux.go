package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sync/atomic"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/video"
)

var desktopWindowID atomic.Uint64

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
	if s.background != nil {
		if err := s.background.release(); err != nil {
			log.Printf("Restore Deepin wallpaper: %v", err)
		}
	}
	if s.window != nil && !s.window.Closed() {
		s.window.Close()
	}
	if s.cleanup != nil {
		s.cleanup()
	}
	s.x11.disconnect(s.x11.conn)
}

func openDesktopVideo(application *app.Application, path string) (*desktopVideo, error) {
	if os.Getenv("XDG_SESSION_TYPE") != "x11" {
		return nil, errors.New("dynamic wallpaper requires a Deepin X11 session")
	}
	x, err := openWallpaperX11()
	if err != nil {
		return nil, err
	}
	s := &desktopVideo{x11: x}
	if err := s.prepare(); err != nil {
		s.close()
		return nil, err
	}
	player, cleanup, err := openVideoPlayer(path)
	if err != nil {
		s.close()
		return nil, err
	}
	s.player, s.cleanup = player, cleanup
	player.Fit(video.Cover)
	player.SetMuted(true)
	player.SetLoop(true)
	s.title = fmt.Sprintf("Deskitty wallpaper %d:%d", os.Getpid(), desktopWindowID.Add(1))
	return s.openWindow(application)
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
