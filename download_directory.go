package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ValidateDownloadDirectory 禁止缓存与永久下载目录重叠，避免缓存淘汰触及用户文件。
func ValidateDownloadDirectory(cacheDir, downloadDir string) error {
	cache, err := resolveDownloadDirectory(cacheDir)
	if err != nil {
		return err
	}
	download, err := resolveDownloadDirectory(downloadDir)
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		cache = strings.ToLower(cache)
		download = strings.ToLower(download)
	}
	contains := func(parent, child string) bool {
		relative, err := filepath.Rel(parent, child)
		return err == nil && (relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))))
	}
	if contains(cache, download) || contains(download, cache) {
		return fmt.Errorf("download directory and cache directory must not overlap")
	}
	return nil
}

func resolveDownloadDirectory(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	current := absolute
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			for n := len(missing) - 1; n >= 0; n-- {
				resolved = filepath.Join(resolved, missing[n])
			}
			return filepath.Clean(resolved), nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}
