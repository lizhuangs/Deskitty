package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxSelectedDesktopIcon(t *testing.T) {
	user, system := t.TempDir(), t.TempDir()
	t.Setenv("HOME", user)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", user)
	t.Setenv("XDG_DATA_DIRS", system)
	entry := filepath.Join("applications", "deskitty.desktop")
	template, err := os.ReadFile("../../packaging/deskitty.desktop")
	if err != nil {
		t.Fatal(err)
	}
	if err := writeLogoFile(filepath.Join(system, entry), template); err != nil {
		t.Fatal(err)
	}
	desktop := filepath.Join(user, "Desktop")
	if err := os.MkdirAll(desktop, 0755); err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(desktop, "壁纸管理.desktop")
	if err := os.WriteFile(copyPath, template, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(desktop, "Deskitty.desktop")
	if err := os.Symlink(filepath.Join(system, entry), link); err != nil {
		t.Fatal(err)
	}
	legacyIcon := filepath.Join(user, "deskitty", "icons", "02.png")
	legacy := strings.Replace(string(template), "Icon="+launcherIcon, "Icon="+legacyIcon, 1)
	if err := writeLogoFile(filepath.Join(user, entry), []byte(legacy)); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	autostart := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "autostart")
	oldLogin := filepath.Join(autostart, "deskitty.desktop")
	login := "[Desktop Entry]\nType=Application\nName=Deskitty\nExec=\"" + desktopExecEscape.Replace(exe) + "\"\nTerminal=false\n"
	if err := writeLogoFile(oldLogin, []byte(login)); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{defaultLogo, "02-A", "02-A"} {
		if err := syncDesktopLogo(id); err != nil {
			t.Fatal(err)
		}
		icon := filepath.Join(user, "icons", "hicolor", "256x256", "apps", launcherIcon+".png")
		if _, err := os.Stat(filepath.Join(user, entry)); !os.IsNotExist(err) {
			t.Fatalf("unexpected user launcher: %v", err)
		}
		want := string(template)
		for _, shortcut := range []string{copyPath, link} {
			content, err := os.ReadFile(shortcut)
			if err != nil || string(content) != want {
				t.Fatalf("shortcut %s does not match selected logo: %v", shortcut, err)
			}
		}
		stat, err := os.Stat(copyPath)
		if err != nil || stat.Mode().Perm() != 0755 {
			t.Fatalf("shortcut permissions changed: %v", err)
		}
		data, err := os.ReadFile(icon)
		if err != nil || !bytes.Equal(data, logoArt(id).png) ||
			!bytes.Equal(runningWindowIcon(id).RGBA, logoArt(id).window.RGBA) {
			t.Fatalf("desktop icon mismatch for %s: %v", id, err)
		}
	}
	loginEntry, err := os.ReadFile(filepath.Join(autostart, "deskitty-login.desktop"))
	if err != nil || !strings.Contains(string(loginEntry), "\nNoDisplay=true\n") || !strings.Contains(string(loginEntry), "\nTryExec=") {
		t.Fatalf("invalid migrated autostart: %s, %v", loginEntry, err)
	}
	if _, err := os.Stat(oldLogin); !os.IsNotExist(err) {
		t.Fatalf("legacy login entry still present: %v", err)
	}
	data, err := exec.Command("python3", "../../scripts/deb-icon.py").Output()
	if err != nil || !bytes.Equal(data, logoArt(defaultLogo).png) {
		t.Fatalf("installed default logo mismatch: %v", err)
	}
}
