package main

import (
	"encoding/binary"
	"os"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var loadWindowGeometry = sync.OnceValues(func() (func(uintptr, uint32) uint32, func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer) {
	lib, err := purego.Dlopen("libxcb.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, nil
	}
	var request func(uintptr, uint32) uint32
	var reply func(uintptr, uint32, *unsafe.Pointer) unsafe.Pointer
	purego.RegisterLibFunc(&request, lib, "xcb_get_geometry")
	purego.RegisterLibFunc(&reply, lib, "xcb_get_geometry_reply")
	return request, reply
})

func nativeWindowPixelWidth(x *wallpaperX11, id uint32) float32 {
	request, response := loadWindowGeometry()
	if request == nil {
		return 0
	}
	reply := response(x.conn, request(x.conn, id), nil)
	if reply == nil {
		return 0
	}
	defer x.free(reply)
	return float32(*(*uint16)(unsafe.Add(reply, 16)))
}

// 与 Viva 一致：环境覆盖、XSETTINGS、Xft.dpi；不能确定 RandR 缩放时跳过自定义裁剪。
func currentWindowScale() float32 {
	for _, name := range []string{"VIVA_SCALE", "QT_SCALE_FACTOR"} {
		if value, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv(name)), 32); err == nil && value > 0 {
			return snapWindowScale(float32(value))
		}
	}
	if os.Getenv("QT_SCREEN_SCALE_FACTORS") != "" {
		return 0
	}
	if value, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv("GDK_SCALE")), 32); err == nil && value > 0 {
		return snapWindowScale(float32(value))
	}
	x, err := openWallpaperX11()
	if err != nil {
		return 0
	}
	defer x.disconnect(x.conn)
	atom := x.atom("_XSETTINGS_S0")
	reply := x.selectionReply(x.conn, x.selection(x.conn, atom), nil)
	if reply != nil {
		owner := *(*uint32)(unsafe.Add(reply, 8))
		x.free(reply)
		if owner != 0 {
			_, settings := x.property(owner, x.atom("_XSETTINGS_SETTINGS"))
			dpi, factor, hasDPI := windowXSettingsScale(settings)
			if dpi > 108 {
				return snapWindowScale(dpi / 96)
			}
			if factor > 1 {
				return snapWindowScale(factor)
			}
			if hasDPI {
				return 1
			}
		}
	}
	_, resource := x.property(x.root, x.atom("RESOURCE_MANAGER"))
	for _, line := range strings.Split(string(resource), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == "Xft.dpi" {
			if dpi, err := strconv.ParseFloat(strings.TrimSpace(value), 32); err == nil && dpi > 0 {
				return snapWindowScale(float32(dpi) / 96)
			}
		}
	}
	return 0
}

func windowXSettingsScale(data []byte) (dpi, factor float32, hasDPI bool) {
	if len(data) < 12 {
		return
	}
	var order binary.ByteOrder = binary.LittleEndian
	if data[0] != 0 {
		order = binary.BigEndian
	}
	count, pos := order.Uint32(data[8:]), 12
	for n := uint32(0); n < count && pos+4 <= len(data); n++ {
		kind, size := data[pos], int(order.Uint16(data[pos+2:]))
		pos += 4
		if pos+size > len(data) {
			return
		}
		name := string(data[pos : pos+size])
		pos = (pos + size + 3) &^ 3
		pos += 4
		if pos+4 > len(data) {
			return
		}
		switch kind {
		case 0:
			value := order.Uint32(data[pos:])
			pos += 4
			if name == "Xft/DPI" {
				dpi, hasDPI = float32(value)/1024, true
			}
			if name == "Gdk/WindowScalingFactor" {
				factor = float32(value)
			}
		case 1:
			size = int(order.Uint32(data[pos:]))
			pos += 4
			pos = (pos + size + 3) &^ 3
		case 2:
			pos += 8
		default:
			return
		}
	}
	return
}
