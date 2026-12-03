package main

import (
	"encoding/json"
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

type appSettings struct {
	Version           int                  `json:"version"`
	Directories       []libraryDirectory   `json:"directories"`
	LatestDirectory   string               `json:"latest_directory"`
	LastTab           int                  `json:"last_tab"`
	Filter            int                  `json:"filter"`
	Ascending         bool                 `json:"ascending"`
	LocalScope        string               `json:"local_scope"`
	CardSize          float32              `json:"card_size"`
	DownloadDirectory string               `json:"download_directory"`
	Wallpaper         wallpaperPreferences `json:"wallpaper"`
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

func readLibraryJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if backup, backupErr := os.ReadFile(path + ".previous"); backupErr == nil {
			data, err = backup, nil
			_ = os.Rename(path+".previous", path)
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, value); err != nil {
		// 保留损坏文件，允许下次写入恢复默认配置。
		_ = os.Rename(path, path+".corrupt-"+time.Now().Format("20060102-150405.000000000"))
	}
	return err
}

func writeLibraryJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".deskitty-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return replaceLibraryFile(name, path)
}
