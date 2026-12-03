package main

import (
	"reflect"
	"testing"
)

func TestSetDesktopWallpaperUsesPrimaryMonitor(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "DDE")
	t.Setenv("XDG_SESSION_TYPE", "x11")
	t.Setenv("DISPLAY", ":0")

	var calls [][]string
	run := func(args ...string) ([]byte, error) {
		calls = append(calls, args)
		if args[0] == "get-property" {
			return []byte(`{"type":"s","data":"HDMI-1"}`), nil
		}
		if args[4] == "GetCurrentWorkspaceBackgroundForMonitor" {
			return []byte(`{"type":"s","data":["file:///home/tudou/%E6%88%91%E7%9A%84%E5%A3%81%E7%BA%B8/01%20night.png"]}`), nil
		}
		return nil, nil
	}
	path := "/home/tudou/我的壁纸/01 night.png"
	if err := setDesktopWallpaperWith(path, run); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"get-property", "org.deepin.dde.Display1", "/org/deepin/dde/Display1", "org.deepin.dde.Display1", "Primary"},
		{"call", "org.deepin.dde.Appearance1", "/org/deepin/dde/Appearance1", "org.deepin.dde.Appearance1", "SetCurrentWorkspaceBackgroundForMonitor", "ss", path, "HDMI-1"},
		{"call", "org.deepin.dde.Appearance1", "/org/deepin/dde/Appearance1", "org.deepin.dde.Appearance1", "GetCurrentWorkspaceBackgroundForMonitor", "s", "HDMI-1"},
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("D-Bus calls = %q, want %q", calls, want)
	}
}
