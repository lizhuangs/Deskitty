package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeepinLoginStartup(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.Symlink(exe, filepath.Join(bin, "deskitty")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	const entry = "[Desktop Entry]\nType=Application\nExec=deskitty\nX-Deepin-GenerateSource=/usr/share/applications/deskitty.desktop\n"
	for _, tc := range []struct {
		name, desktop string
		keepLogin     bool
	}{
		{"enabled", entry + "Hidden=false\n", false},
		{"disabled", entry + "Hidden=true\n", true},
		{"custom", "[Desktop Entry]\nExec=deskitty\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", dir)
			if err := setLoginStartup(true); err != nil {
				t.Fatal(err)
			}
			dde := filepath.Join(dir, "autostart", "deskitty.desktop")
			login := filepath.Join(dir, "autostart", "deskitty-login.desktop")
			if err := os.WriteFile(dde, []byte(tc.desktop), 0600); err != nil {
				t.Fatal(err)
			}
			for _, update := range []func() error{migrateLoginStartup, func() error { return setLoginStartup(true) }} {
				if err := update(); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(login); tc.keepLogin && err != nil || !tc.keepLogin && !os.IsNotExist(err) {
					t.Fatalf("keep login = %t, stat: %v", tc.keepLogin, err)
				}
				if got, err := os.ReadFile(dde); err != nil || string(got) != tc.desktop {
					t.Fatalf("Deepin entry changed: %s, %v", got, err)
				}
			}
			if err := os.WriteFile(login, []byte("custom"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := migrateLoginStartup(); err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(login); err != nil || string(got) != "custom" {
				t.Fatalf("custom login entry changed: %s, %v", got, err)
			}
		})
	}
}
