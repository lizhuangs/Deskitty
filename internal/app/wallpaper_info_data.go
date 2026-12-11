package app

import (
	"context"
	"os"
	"strings"
	"time"
)

type wallpaperInfoData struct {
	Title, Resolution, Size, Downloaded, ID string
}

// knownPaths 可携带下载目录变更前已登记的原文件位置。
func (m *DownloadManager) wallpaperInfo(ctx context.Context, item OnlineItem, knownPaths ...string) wallpaperInfoData {
	info := wallpaperInfoData{
		Title: strings.TrimSpace(item.Title), Resolution: resolutionLabel(item.Width, item.Height),
		Size: tr("未知"), Downloaded: tr("未下载"), ID: item.ID,
	}
	if info.Title == "" {
		info.Title = tr("未知")
	}
	if info.Resolution == "" {
		info.Resolution = tr("未知")
	}
	if m == nil || ctx.Err() != nil {
		return info
	}
	for _, path := range append([]string{m.FullPath(item)}, knownPaths...) {
		if path == "" {
			continue
		}
		stat, err := os.Stat(path)
		if err != nil || !stat.Mode().IsRegular() || stat.Size() == 0 {
			continue
		}
		info.Size = mediaSizeLabel(stat.Size())
		// 下载器在临时文件落盘后以硬链接发布原文件，内容修改时间对应完成写入时间。
		info.Downloaded = stat.ModTime().Local().Format(time.DateTime)
		if resolution := localMediaResolution(path, item.Type == 1); resolution != "" {
			info.Resolution = resolution
		}
		return info
	}
	if m.client == nil || ctx.Err() != nil || item.ID == "" {
		return info
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	detail, err := m.client.Detail(ctx, item.ID)
	if err == nil {
		if title := strings.TrimSpace(detail.Title); title != "" {
			info.Title = title
		}
		if resolution := resolutionLabel(detail.Width, detail.Height); resolution != "" {
			info.Resolution = resolution
		}
	}
	url := fullWallpaperURL(detail, item)
	if url == "" {
		url = item.CosURL
	}
	if url != "" && ctx.Err() == nil {
		// 将已选出的原文件地址传给 HEAD 查询，避免再次请求详情。
		if size := m.client.downloadSize(ctx, OnlineItem{CosURL: url}); size > 0 {
			info.Size = mediaSizeLabel(size)
		}
	}
	return info
}
