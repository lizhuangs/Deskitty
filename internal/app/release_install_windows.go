package app

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

func startInstaller(path string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	installer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	args, err := windows.UTF16PtrFromString(`/DIR="` + filepath.Dir(exe) + `" /SILENT /NORESTART /CLOSEAPPLICATIONS`)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, installer, args, nil, windows.SW_SHOWNORMAL)
}
