package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"

	"github.com/vivaui/viva/app"
)

const desktopWindowClass = "deskitty"

func runningWindowIcon(id string) app.WindowIcon { return logoArt(id).window }

// 用户级入口沿用已安装入口的命令和翻译。每款图标有独立文件名，
// 桌面环境收到入口变更后可以按新路径加载，无需清理全局缓存。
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
	local := filepath.Join(home, entry)
	var source []byte
	for _, dir := range append([]string{home}, filepath.SplitList(dirs)...) {
		if !filepath.IsAbs(dir) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		source = data
		break
	}
	if source == nil {
		return nil
	}
	icon := filepath.Join(home, "deskitty", "icons", knownLogo(id)+".png")
	if err := writeLogoFile(icon, logoArt(id).png); err != nil {
		return err
	}
	updated, err := desktopEntryIcon(source, icon)
	if err != nil {
		return err
	}
	if err := writeLogoFile(local, updated); err != nil {
		return err
	}
	return syncDesktopShortcuts(local, icon)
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
