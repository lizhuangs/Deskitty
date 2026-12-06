package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/vivaui/viva/gfx"
)

func (g *gallery) loadDetailImage(ctx context.Context, page *discoveryDetail, manager *DownloadManager, detail, card OnlineItem) {
	bitmap, err := manager.detailBitmap(ctx, detail, card)
	if ctx.Err() != nil {
		return
	}
	g.post(func() {
		if page == g.detailPage && ctx.Err() == nil {
			page.image = bitmap
			page.imageError = err != nil
		}
	})
}

func (m *DownloadManager) detailBitmap(ctx context.Context, detail, card OnlineItem) (gfx.Bitmap, error) {
	select {
	case m.slots <- struct{}{}:
		defer func() { <-m.slots }()
	case <-ctx.Done():
		return gfx.Bitmap{}, ctx.Err()
	}
	// 独立存放详情高清图；预览缓存的容量清理会递归覆盖此目录。
	purpose := filepath.Join("preview", "detail")
	path := m.FullPath(card)
	if path == "" {
		path = m.existing(card, purpose)
	}
	if path == "" {
		m.TrimCache(512 << 20)
		seen := make(map[string]bool)
		lastErr := errors.New("detail image URL unavailable")
		for _, candidate := range []string{
			detail.Resolutions["url_4k"], detail.CosURL, card.Resolutions["url_4k"], card.CosURL,
			detail.Resolutions["url_2k"], card.Resolutions["url_2k"],
			detail.Resolutions["url_1080p"], card.Resolutions["url_1080p"],
		} {
			if ctx.Err() != nil {
				return gfx.Bitmap{}, ctx.Err()
			}
			url := strings.TrimSpace(candidate)
			if url == "" || seen[url] {
				continue
			}
			seen[url] = true
			path, lastErr = downloadMedia(ctx, m.client.HTTP, url, m.folder(card, purpose), onlineFileName(card), false, nil)
			if lastErr == nil {
				break
			}
		}
		if lastErr != nil {
			return gfx.Bitmap{}, lastErr
		}
	}
	if err := ctx.Err(); err != nil {
		return gfx.Bitmap{}, err
	}
	release := m.Pin(path)
	defer release()
	return loadBitmap(path, 3840)
}
