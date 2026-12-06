package app

import (
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

func setLoginStartup(enabled bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		err := key.DeleteValue("Deskitty")
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return key.SetStringValue("Deskitty", syscall.EscapeArg(exe))
}

func minimizeMainWindow(title string) bool {
	if window := namedWindow("", title); window != 0 {
		user32.NewProc("ShowWindow").Call(window, 7)
		return true
	}
	return false
}
