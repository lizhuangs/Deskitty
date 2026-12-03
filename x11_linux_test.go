package main

import (
	"os"
	"testing"
)

func TestReadDesktopRect(t *testing.T) {
	got, err := readDesktopRect(func(args ...string) ([]byte, error) {
		return []byte(`{"type":"(nnqq)","data":[-1920,0,1920,1080]}`), nil
	})
	if err != nil || got != (desktopRect{-1920, 0, 1920, 1080}) {
		t.Fatalf("readDesktopRect() = %+v, %v", got, err)
	}
}

func TestWindowStackOrder(t *testing.T) {
	if !windowBelow([]uint32{10, 11, 12}, 10, 11) {
		t.Fatal("wallpaper window should be below its desktop host")
	}
}

func TestEquivalentWallpaperURI(t *testing.T) {
	if !sameBackground("file:////tmp/desktop%20image.png", "file:///tmp/desktop image.png") {
		t.Fatal("Deepin and Go file URIs should identify the same image")
	}
}

func TestLiveDeepinWallpaperHost(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_X11") != "1" {
		t.Skip("set DESKITTY_TEST_X11=1 to exercise the active Deepin desktop")
	}
	x, err := openWallpaperX11()
	if err != nil {
		t.Fatal(err)
	}
	defer x.disconnect(x.conn)
	host, frame := x.desktopHost()
	if host == 0 || frame == 0 || !x.composited() || x.currentWorkspace() == 0 {
		t.Fatalf("missing Deepin X11 workspace, host %#x or frame %#x", host, frame)
	}
}
