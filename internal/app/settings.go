package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type libraryDirectory struct {
	Path       string    `json:"path"`
	SelectedAt time.Time `json:"selected_at"`
}

// 零值表示尚未手动选择，按窗口逻辑宽度推荐列数。
type gridPreferences struct {
	Normal    int `json:"normal,omitempty"`
	Maximized int `json:"maximized,omitempty"`
}

type appSettings struct {
	Shortcuts           shortcutBindings     `json:"shortcuts,omitzero"`
	Language            string               `json:"language,omitempty"`
	Logo                string               `json:"logo,omitempty"`
	UpdateProxy         string               `json:"update_proxy,omitempty"`
	UpdateProxyDisabled bool                 `json:"update_proxy_disabled,omitempty"`
	Version             int                  `json:"version"`
	Directories         []libraryDirectory   `json:"directories"`
	LatestDirectory     string               `json:"latest_directory"`
	Filter              int                  `json:"filter"`
	Ascending           bool                 `json:"ascending"`
	LocalScope          string               `json:"local_scope"`
	CardSize            float32              `json:"card_size"`
	GridColumns         gridPreferences      `json:"grid_columns"`
	DownloadDirectory   string               `json:"download_directory"`
	Wallpaper           wallpaperPreferences `json:"wallpaper"`
}

func canonicalLibraryPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	absolute = filepath.Clean(absolute)
	// 文件删除后仍可通过现存的父目录恢复与索引相同的路径。
	for candidate := absolute; ; candidate = filepath.Dir(candidate) {
		resolved, resolveErr := filepath.EvalSymlinks(candidate)
		if resolveErr == nil {
			suffix, err := filepath.Rel(candidate, absolute)
			if err == nil {
				absolute = filepath.Join(resolved, suffix)
			}
			break
		}
		if !errors.Is(resolveErr, os.ErrNotExist) || filepath.Dir(candidate) == candidate {
			break
		}
	}
	if runtime.GOOS == "windows" {
		absolute = strings.ToLower(absolute)
	}
	return absolute, nil
}
