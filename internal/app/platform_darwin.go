package app

/*
#cgo LDFLAGS: -framework AppKit -framework AVFoundation -framework CoreMedia -framework CoreGraphics -framework QuartzCore -framework ServiceManagement
#include <stdlib.h>

char *deskitty_set_wallpaper(const char *path);
void *deskitty_video_prepare(const char *path);
void deskitty_video_release_asset(void *asset);
void *deskitty_video_open(void *asset);
int deskitty_video_state(void *session, int show);
int deskitty_desktop_inactive(void);
void deskitty_video_visibility(void *session, int pauseWhenCovered);
void deskitty_video_close(void *session);
char *deskitty_set_login_startup(int enabled);
char *deskitty_trash_file(const char *path);
int deskitty_minimize_window(const char *title);
unsigned char *deskitty_video_thumbnail(const char *path, int limit, int *size);
*/
import "C"

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui/video"
	"golang.org/x/sys/unix"
)

var sampleDirectory = defaultPicturesDirectory()

func defaultPicturesDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Pictures")
}

func initializePlatform() (func(), error) { return func() {}, nil }

func applyStaticWallpaper(path string) error {
	root, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	return importWallpaper(path, filepath.Join(root, "Deskitty", "wallpapers"), func(imported string) error {
		nativePath := C.CString(imported)
		defer C.free(unsafe.Pointer(nativePath))
		return darwinError(C.deskitty_set_wallpaper(nativePath))
	})
}

func darwinError(message *C.char) error {
	if message == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(message))
	return errors.New(C.GoString(message))
}

func setLoginStartup(enabled bool) error {
	var flag C.int
	if enabled {
		flag = 1
	}
	return darwinError(C.deskitty_set_login_startup(flag))
}

func minimizeMainWindow(title string) bool {
	nativeTitle := C.CString(title)
	defer C.free(unsafe.Pointer(nativeTitle))
	return C.deskitty_minimize_window(nativeTitle) != 0
}

func trashLocalFile(path string) error {
	absolute, err := localFileActionPath(path)
	if err != nil {
		return err
	}
	nativePath := C.CString(absolute)
	defer C.free(unsafe.Pointer(nativePath))
	return darwinError(C.deskitty_trash_file(nativePath))
}

func removeLocalFilePlatform(path string) error { return unix.Unlink(path) }

func openVideoPlayer(path string) (*video.Player, func(), error) {
	player, err := video.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return player, func() { player.Close() }, nil
}

func videoThumbnail(path string, limit int) (gfx.Bitmap, error) {
	if limit < 1 || limit > 4096 {
		return gfx.Bitmap{}, errors.New("invalid video thumbnail size limit")
	}
	nativePath := C.CString(path)
	defer C.free(unsafe.Pointer(nativePath))
	var size C.int
	data := C.deskitty_video_thumbnail(nativePath, C.int(limit), &size)
	if data == nil {
		return gfx.Bitmap{}, errors.New("AVFoundation could not read a video frame")
	}
	defer C.free(unsafe.Pointer(data))
	decoded, err := png.Decode(bytes.NewReader(C.GoBytes(unsafe.Pointer(data), size)))
	if err != nil {
		return gfx.Bitmap{}, err
	}
	return bitmapFromImage(decoded, limit), nil
}

func windowFrameOffset(_ string, _ gfx.Rect) (gfx.Point, float32, bool) {
	return gfx.Point{}, 0, false
}

func windowWorkArea(_ windowGeometry) gfx.Rect { return gfx.Rect{} }

type desktopVideo struct{ handle unsafe.Pointer }

func (*gallery) desktopInactive() bool { return C.deskitty_desktop_inactive() != 0 }

func (g *gallery) updatePlaybackVisibility(s *desktopVideo) {
	var enabled C.int
	if g.library == nil || !g.library.Settings().Wallpaper.KeepPlayingWhenCovered {
		enabled = 1
	}
	C.deskitty_video_visibility(s.handle, enabled)
}

func (s *desktopVideo) close() {
	if s != nil && s.handle != nil {
		handle := s.handle
		s.handle = nil
		C.deskitty_video_close(handle)
	}
}

func (s *desktopVideo) healthy() bool {
	return s != nil && s.handle != nil && C.deskitty_video_state(s.handle, 0) == 1
}
func (*desktopVideo) backgroundOverridden() bool { return false }

func (s *desktopVideo) waitAndAttach(application *app.Application, done func(error)) {
	deadline := time.Now().Add(10 * time.Second)
	var check func()
	check = func() {
		if s.handle != nil {
			switch C.deskitty_video_state(s.handle, 1) {
			case 1:
				done(nil)
				return
			case 0:
				if time.Now().Before(deadline) {
					application.PostAfter(100*time.Millisecond, check)
					return
				}
			}
		}
		done(errors.New("could not display the desktop video"))
	}
	check()
}

func prepareDesktopVideo(path string) (*desktopPreparation, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("desktop video must be a regular file")
	}
	nativePath := C.CString(path)
	defer C.free(unsafe.Pointer(nativePath))
	asset := C.deskitty_video_prepare(nativePath)
	if asset == nil {
		return nil, errors.New("could not open video on the desktop displays")
	}
	return &desktopPreparation{
		release: func() { C.deskitty_video_release_asset(asset) },
		open: func(*app.Application) (*desktopVideo, error) {
			handle := C.deskitty_video_open(asset)
			if handle == nil {
				return nil, errors.New("could not open video on the desktop displays")
			}
			return &desktopVideo{handle: handle}, nil
		},
	}, nil
}
