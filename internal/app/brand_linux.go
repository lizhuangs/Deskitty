package app

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/vivaui/viva/app"
)

const desktopWindowClass = "deskitty"

func runningWindowIcon(id string) app.WindowIcon { return logoArt(id).window }

const launcherIcon = "deskitty-wallpaper-manager"

// 系统入口始终归软件包所有；每个用户只覆盖同名主题图标。
func syncDesktopLogo(id string) error {
	home := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(home) {
		dir, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		home = filepath.Join(dir, ".local", "share")
	}
	entry := filepath.Join("applications", "deskitty.desktop")
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	if err := migrateLoginStartup(); err != nil {
		return err
	}
	for _, dir := range filepath.SplitList(dirs) {
		if !filepath.IsAbs(dir) {
			continue
		}
		installed := filepath.Join(dir, entry)
		template, err := os.ReadFile(installed)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		theme := filepath.Join(home, "icons", "hicolor")
		icon := filepath.Join(theme, "256x256", "apps", launcherIcon+".png")
		data := logoArt(id).png
		if old, _ := os.ReadFile(icon); !bytes.Equal(old, data) {
			if err := writeLogoFile(icon, data); err != nil {
				return err
			}
			if _, err := os.Stat(filepath.Join(theme, "icon-theme.cache")); err == nil {
				if err := exec.Command("gtk-update-icon-cache", "--force", "--ignore-theme-index", theme).Run(); err != nil {
					return err
				}
			}
			now := time.Now()
			if err := os.Chtimes(theme, now, now); err != nil {
				return err
			}
		}
		if err := syncDesktopShortcuts(installed, launcherIcon); err != nil {
			return err
		}
		// 仅清理旧版本按模板生成的副本，保留用户自己编辑的启动器。
		local := filepath.Join(home, entry)
		previous := bytes.Replace(template, []byte("Icon="+launcherIcon+"\n"), []byte("Icon=deskitty\n"), 1)
		content, err := os.ReadFile(local)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, oldID := range logoIDs {
			generated, err := desktopEntryIcon(previous, filepath.Join(home, "deskitty", "icons", oldID+".png"))
			if err != nil {
				return err
			}
			if bytes.Equal(content, generated) {
				return os.Remove(local)
			}
		}
		return nil
	}
	return nil
}

func writeLogoFile(path string, data []byte) error {
	old, err := os.ReadFile(path)
	if err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".deskitty-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
