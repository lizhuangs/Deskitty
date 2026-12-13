package app

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"
)

var wallpaperImportMu sync.Mutex

func importWallpaper(path, dir string, apply func(string) error) error {
	wallpaperImportMu.Lock()
	defer wallpaperImportMu.Unlock()
	source, err := os.Open(path)
	if err != nil {
		return err
	}
	defer source.Close()
	config, format, err := image.DecodeConfig(source)
	if err != nil {
		return err
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return fmt.Errorf("image dimensions exceed the supported limit")
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return err
	}
	extension := ".png"
	if format == "jpeg" {
		extension = ".jpg"
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, source); err != nil {
		return err
	}
	target := filepath.Join(dir, fmt.Sprintf("wallpaper-%x%s", hash.Sum(nil), extension))
	info, err := os.Lstat(target)
	created := os.IsNotExist(err)
	if created {
		if _, err := source.Seek(0, io.SeekStart); err != nil {
			return err
		}
		if err := writeWallpaper(source, format, target); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else if !info.Mode().IsRegular() {
		return fmt.Errorf("invalid wallpaper cache file")
	}
	if err := apply(target); err != nil {
		if created {
			_ = os.Remove(target)
		}
		return err
	}
	now := time.Now()
	_ = os.Chtimes(target, now, now)
	trimWallpaperHistory(dir, target)
	return nil
}

func writeWallpaper(source io.Reader, format, target string) error {
	file, err := os.CreateTemp(filepath.Dir(target), ".wallpaper-*.part")
	if err != nil {
		return err
	}
	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()
	if format == "png" || format == "jpeg" {
		// 系统原生支持的格式直接复制，避免全尺寸解码和 PNG 压缩。
		_, err = io.Copy(file, source)
	} else {
		var decoded image.Image
		decoded, _, err = image.Decode(source)
		if err == nil {
			err = png.Encode(file, decoded)
		}
	}
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), target)
}

// 兼容旧版随机数字文件名，只淘汰程序生成的副本。
var wallpaperCopyName = regexp.MustCompile(`^wallpaper-([0-9]{1,10}|[0-9a-f]{64})\.(png|jpg)$`)

func trimWallpaperHistory(dir, current string) {
	const historyLimit = 5
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var history []os.FileInfo
	for _, entry := range entries {
		if entry.Name() == filepath.Base(current) || !wallpaperCopyName.MatchString(entry.Name()) {
			continue
		}
		if info, err := entry.Info(); err == nil && info.Mode().IsRegular() {
			history = append(history, info)
		}
	}
	sort.Slice(history, func(i, j int) bool { return history[i].ModTime().After(history[j].ModTime()) })
	for i, info := range history {
		if i >= historyLimit-1 {
			_ = os.Remove(filepath.Join(dir, info.Name()))
		}
	}
}
