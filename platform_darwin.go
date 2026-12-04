package main

/*
#cgo LDFLAGS: -framework AppKit -framework AVFoundation -framework CoreMedia -framework CoreGraphics -framework ServiceManagement
#include <stdlib.h>

char *deskitty_set_wallpaper(const char *path);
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

func tryLockDesktop(file *os.File) (bool, error) {
	err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}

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

var errDarwinDynamicWallpaper = errors.New("macOS 暂不支持设置动态桌面壁纸")

type desktopVideo struct{}

func (*desktopVideo) close()                     {}
func (*desktopVideo) healthy() bool              { return false }
func (*desktopVideo) backgroundOverridden() bool { return false }

func (*desktopVideo) waitAndAttach(_ *app.Application, done func(error)) {
	done(errDarwinDynamicWallpaper)
}

func openDesktopVideo(_ *app.Application, _ string) (*desktopVideo, error) {
	return nil, errDarwinDynamicWallpaper
}
