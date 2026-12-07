package app

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func syncDesktopShortcuts(installed, icon string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	desktop := filepath.Join(home, "Desktop")
	if out, err := exec.Command("xdg-user-dir", "DESKTOP").Output(); err == nil {
		if dir := strings.TrimSpace(string(out)); filepath.IsAbs(dir) {
			desktop = dir
		}
	}
	if desktop == home {
		return nil
	}
	entries, err := os.ReadDir(desktop)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".desktop") {
			continue
		}
		path := filepath.Join(desktop, entry.Name())
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil || !deskittyDesktopEntry(data) {
			continue
		}
		updated, err := desktopEntryIcon(data, icon)
		if err != nil {
			return err
		}
		if bytes.Equal(updated, data) {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			// 修复旧版本把桌面链接指向用户级入口的情况。
			dir, err := os.MkdirTemp(desktop, ".deskitty-*")
			if err != nil {
				return err
			}
			link := filepath.Join(dir, "link")
			err = os.Symlink(installed, link)
			if err == nil {
				err = os.Rename(link, path)
			}
			os.RemoveAll(dir)
			if err != nil {
				return err
			}
		} else if err := os.WriteFile(path, updated, 0); err != nil {
			// 原位更新保留快捷方式的执行权限和文件扩展属性。
			return err
		}
	}
	return nil
}

func deskittyDesktopEntry(data []byte) bool {
	main := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			main = line == "[Desktop Entry]"
		}
		if main && strings.HasPrefix(line, "Exec=") {
			fields := strings.Fields(strings.TrimPrefix(line, "Exec="))
			return len(fields) > 0 && filepath.Base(strings.Trim(fields[0], "\"")) == "deskitty"
		}
	}
	return false
}
