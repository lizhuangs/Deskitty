package app

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

func localWallpaperInfo(ctx context.Context, library *localLibrary, p picture) wallpaperInfoData {
	info := wallpaperInfoData{
		Title: filepath.Base(p.path), Resolution: tr("未知"), Size: tr("未知"),
		Downloaded: tr("无下载记录"), ID: tr("未知"),
	}
	stat, err := os.Stat(p.path)
	if err != nil || !stat.Mode().IsRegular() || ctx.Err() != nil {
		return info
	}
	info.Size = mediaSizeLabel(stat.Size())
	if resolution := localMediaResolution(p.path, p.isVideo); resolution != "" {
		info.Resolution = resolution
	}
	if library == nil {
		return info
	}
	library.mu.Lock()
	record := library.titles[p.path]
	library.mu.Unlock()
	if record.contentID == "" || record.md5 == "" {
		return info
	}
	// 文件即使保留名称和修改时间也可能已被替换，来源标识仅随匹配的内容摘要展示。
	entry, err := hashLibraryEntry(ctx, p.path, p.isVideo)
	if err == nil && entry.MD5 == record.md5 {
		info.ID = record.contentID
		info.Title = record.text
		info.Downloaded = time.Unix(0, entry.Modified).Local().Format(time.DateTime)
	}
	return info
}
