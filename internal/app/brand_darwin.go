package app

/*
#include <stddef.h>
char *deskitty_apply_logo(const void *png, size_t length, int useDefault);
*/
import "C"
import (
	"unsafe"

	"github.com/vivaui/viva/app"
)

const desktopWindowClass = "deskitty"

// Dock 属于整个应用。无窗口或仅显示菜单栏时，也由 syncDesktopLogo 同步。
func runningWindowIcon(string) app.WindowIcon { return app.WindowIcon{} }

func syncDesktopLogo(id string) error {
	data := logoArt(id).png
	var useDefault C.int
	if knownLogo(id) == defaultLogo {
		useDefault = 1
	}
	return darwinError(C.deskitty_apply_logo(unsafe.Pointer(&data[0]), C.size_t(len(data)), useDefault))
}
