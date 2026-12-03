package main

import (
	"errors"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui/video"
)

func (s *desktopVideo) prepare() error {
	if !s.x11.composited() {
		return errors.New("dynamic wallpaper requires an active X11 compositor")
	}
	s.host, s.frame = s.x11.desktopHost()
	if s.host == 0 {
		return errors.New("could not find the Deepin desktop window")
	}
	var err error
	if s.monitor, err = primaryMonitor(); err != nil {
		return err
	}
	if s.rect, err = readDesktopRect(runWallpaperBusctl); err != nil {
		return err
	}
	s.workspace = s.x11.currentWorkspace()
	if s.workspace == 0 {
		return errors.New("could not find the current X11 workspace")
	}
	return nil
}

func (s *desktopVideo) waitAndAttach(application *app.Application, done func(error)) {
	deadline := time.Now().Add(8 * time.Second)
	var check func()
	check = func() {
		switch {
		case s.closed || s.window.Closed():
			done(errors.New("wallpaper window closed while loading"))
			return
		case s.player.Err() != nil:
			done(s.player.Err())
			return
		case time.Now().After(deadline):
			done(errors.New("wallpaper playback did not become ready within 8 seconds"))
			return
		}
		if s.handle == 0 {
			s.handle = s.x11.findPlaybackWindow(s.title)
			if s.handle != 0 {
				if err := s.x11.makeDesktopWindow(s.handle, s.rect); err != nil {
					done(err)
					return
				}
				s.frames = 0
			}
		}
		mapped, below := s.x11.managedOrder(s.handle, s.host)
		if s.handle != 0 && mapped && !below {
			if err := s.x11.lowerDesktopWindow(s.handle, s.host); err != nil {
				done(err)
				return
			}
		}
		if s.handle != 0 && mapped && below && s.frames != 0 && s.player.State() == video.Ready {
			if s.x11.currentWorkspace() != s.workspace {
				done(errors.New("X11 workspace changed while loading wallpaper"))
				return
			}
			var err error
			s.background, err = acquireDesktopBackground(s.monitor, s.workspace, s.rect, s.x11, s.host)
			if err == nil {
				s.watchBackground()
			}
			done(err)
			return
		}
		application.PostAfter(80*time.Millisecond, check)
	}
	check()
}

func (s *desktopVideo) healthy() bool {
	if s == nil || s.closed || s.window.Closed() || s.player.Err() != nil || !s.x11.composited() {
		return false
	}
	if visible, _ := s.x11.windowFlags(s.host); !visible {
		return false
	}
	if visible, override := s.x11.windowFlags(s.handle); !visible || override {
		return false
	}
	_, below := s.x11.managedOrder(s.handle, s.host)
	return below && !s.backgroundOverridden()
}
