package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	ddeDisplayService    = "org.deepin.dde.Display1"
	ddeDisplayObject     = "/org/deepin/dde/Display1"
	ddeAppearanceService = "org.deepin.dde.Appearance1"
	ddeAppearanceObject  = "/org/deepin/dde/Appearance1"
)

func applyStaticWallpaper(path string) error {
	base := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return importWallpaper(path, filepath.Join(base, "deskitty", "wallpapers"), setDesktopWallpaper)
}

func setDesktopWallpaper(path string) error {
	desktopBackgrounds.Lock()
	defer desktopBackgrounds.Unlock()
	return setDesktopWallpaperWith(path, runWallpaperBusctl)
}

func setDesktopWallpaperWith(path string, run func(...string) ([]byte, error)) error {
	desktops := strings.Split(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), ":")
	if os.Getenv("XDG_SESSION_TYPE") != "x11" || os.Getenv("DISPLAY") == "" ||
		(!slices.Contains(desktops, "dde") && !slices.Contains(desktops, "deepin")) {
		return fmt.Errorf("static wallpaper requires a Deepin desktop (DDE) X11 session")
	}
	monitor, err := readPrimaryMonitor(run)
	if err != nil {
		return err
	}
	return changeDDEBackground(path, monitor, run)
}

func primaryMonitor() (string, error) {
	return readPrimaryMonitor(runWallpaperBusctl)
}

func readPrimaryMonitor(run func(...string) ([]byte, error)) (string, error) {
	output, err := run("get-property", ddeDisplayService, ddeDisplayObject, ddeDisplayService, "Primary")
	if err != nil {
		return "", fmt.Errorf("read Deepin primary monitor: %w", err)
	}
	var property struct {
		Type string `json:"type"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(output, &property); err != nil {
		return "", fmt.Errorf("decode Deepin primary monitor: %w", err)
	}
	if property.Type != "s" || property.Data == "" {
		return "", fmt.Errorf("Deepin did not report a primary monitor")
	}
	return property.Data, nil
}

func runWallpaperBusctl(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "busctl", append([]string{"--user", "--json=short", "--"}, args...)...)
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("Deepin D-Bus call timed out: %w", ctx.Err())
	}
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail != "" {
			return nil, fmt.Errorf("busctl: %w: %s", err, detail)
		}
		return nil, fmt.Errorf("run busctl: %w", err)
	}
	return output, nil
}
