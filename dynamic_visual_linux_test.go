package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"testing"
	"time"
)

func prepareDesktopVisualTest(t *testing.T, x *wallpaperX11) func() error {
	t.Helper()
	if os.Getenv("DESKITTY_TEST_DESKTOP_VISUAL") != "1" {
		return func() error { return nil }
	}
	property := x.atom("_NET_SHOWING_DESKTOP")
	previous := x.windowList(x.root, property)
	if len(previous) != 1 {
		t.Fatal("window manager does not report Show Desktop state")
	}
	show := func(value uint32) error {
		event := x11ClientEvent{response: 33, format: 32, window: x.root, messageType: property}
		event.data[0] = value
		return x.checkWindowRequest("set Show Desktop state", x.sendEvent(x.conn, 0, x.root, 1<<19|1<<20, &event))
	}
	if err := show(1); err != nil {
		t.Fatal(err)
	}
	// 在调用方关闭 X11 连接前恢复，使用测试专用连接保证 Cleanup 可独立执行。
	t.Cleanup(func() {
		restoreX, err := openWallpaperX11()
		if err != nil {
			t.Error(err)
			return
		}
		defer restoreX.disconnect(restoreX.conn)
		event := x11ClientEvent{response: 33, format: 32, window: restoreX.root, messageType: property}
		event.data[0] = previous[0]
		if err := restoreX.checkWindowRequest("restore Show Desktop", restoreX.sendEvent(restoreX.conn, 0, restoreX.root, 1<<19|1<<20, &event)); err != nil {
			t.Error(err)
		}
	})
	time.Sleep(1250 * time.Millisecond)
	baseline, err := desktopScreenshot()
	if err != nil {
		t.Fatal(err)
	}
	return func() error {
		active, err := desktopScreenshot()
		if err != nil {
			return err
		}
		if os.Getenv("DESKITTY_TEST_DESKTOP_CAPTURE") == "1" {
			for name, shot := range map[string]image.Image{"desktop-managed-baseline": baseline, "desktop-managed-active": active} {
				f, err := os.Create(".build/" + name + ".png")
				if err == nil {
					png.Encode(f, shot)
					f.Close()
				}
			}
		}
		return compareDesktopVideo(baseline, active)
	}
}

func desktopScreenshot() (image.Image, error) {
	output, err := exec.Command("import", "-window", "root", "png:-").Output()
	if err != nil {
		return nil, fmt.Errorf("capture X11 desktop: %w", err)
	}
	return png.Decode(bytes.NewReader(output))
}

func compareDesktopVideo(before, active image.Image) error {
	bounds := active.Bounds()
	if before.Bounds() != bounds {
		return fmt.Errorf("desktop geometry changed during playback")
	}
	red, iconPixels, dockPixels := 0, 0, 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := active.At(x, y).RGBA()
			if r > 60000 && g < 2500 && b < 2500 {
				red++
				continue
			}
			br, bg, bb, _ := before.At(x, y).RGBA()
			if !desktopColorClose(r, br) || !desktopColorClose(g, bg) || !desktopColorClose(b, bb) {
				continue
			}
			if y > bounds.Max.Y-bounds.Dy()/16 {
				dockPixels++
			} else {
				iconPixels++
			}
		}
	}
	if red < bounds.Dx()*bounds.Dy()/2 || iconPixels < 25 || dockPixels < 25 {
		return fmt.Errorf("desktop layers not visible: video pixels=%d, matching icon pixels=%d, matching dock pixels=%d", red, iconPixels, dockPixels)
	}
	return nil
}

func desktopColorClose(active, before uint32) bool {
	const tolerance = 4 * 257
	return max(active, before)-min(active, before) <= tolerance
}
