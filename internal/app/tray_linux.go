package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var desktopExecEscape = strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%")

func setLoginStartup(enabled bool) error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(config, "autostart")
	path := filepath.Join(dir, "deskitty-login.desktop")
	if !enabled {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.ContainsAny(exe, "\r\n") {
		return errors.New("executable path contains a line break")
	}
	if data, err := os.ReadFile(filepath.Join(dir, "deskitty.desktop")); err == nil && deepinStartsDeskitty(string(data), exe) {
		return removeDuplicateLogin(path, exe)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".deskitty-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.WriteString(loginDesktopEntry(exe))
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func loginDesktopEntry(exe string) string {
	return fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Deskitty\nExec=\"%s\"\nTryExec=%s\nNoDisplay=true\nIcon=%s\nTerminal=false\n", desktopExecEscape.Replace(exe), strings.ReplaceAll(exe, `\`, `\\`), launcherIcon)
}

// DDE 生成的登录项再次启动程序时，会触发单实例逻辑显示主窗口。
func deepinStartsDeskitty(entry, exe string) bool {
	if !strings.Contains(entry, "\nX-Deepin-GenerateSource=/usr/share/applications/deskitty.desktop\n") ||
		!strings.Contains(entry, "\nExec=deskitty\n") || strings.Contains(entry, "\nHidden=true") {
		return false
	}
	target, err := exec.LookPath("deskitty")
	if err != nil {
		return false
	}
	installed, err := os.Stat(target)
	if err != nil {
		return false
	}
	current, err := os.Stat(exe)
	return err == nil && os.SameFile(installed, current)
}

func removeDuplicateLogin(path, exe string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || string(data) != loginDesktopEntry(exe) {
		return err
	}
	return os.Remove(path)
}

// 旧版同名自启动入口被 DDE 当作可卸载应用。只迁移程序生成的内容。
func migrateLoginStartup() error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	old := filepath.Join(config, "autostart", "deskitty.desktop")
	data, err := os.ReadFile(old)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	legacy := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Deskitty\nExec=\"%s\"\nTerminal=false\n", desktopExecEscape.Replace(exe))
	if deepinStartsDeskitty(string(data), exe) {
		return removeDuplicateLogin(filepath.Join(config, "autostart", "deskitty-login.desktop"), exe)
	}
	if string(data) != legacy {
		return nil
	}
	if err := setLoginStartup(true); err != nil {
		return err
	}
	return os.Remove(old)
}

func minimizeMainWindow(title string) bool {
	x, err := openWallpaperX11()
	if err != nil {
		return false
	}
	defer x.disconnect(x.conn)
	name := x.atom("_NET_WM_NAME")
	for _, id := range x.windowList(x.root, x.atom("_NET_CLIENT_LIST")) {
		_, value := x.property(id, name)
		if string(value) != title {
			continue
		}
		event := x11ClientEvent{response: 33, format: 32, window: id, messageType: x.atom("WM_CHANGE_STATE")}
		event.data[0] = 3
		return x.checkWindowRequest("minimize Deskitty", x.sendEvent(x.conn, 0, x.root, (1<<19)|(1<<20), &event)) == nil
	}
	return false
}
