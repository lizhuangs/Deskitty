package app

import (
	"slices"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// 鼠标悬停的卡片优先于键盘焦点，避免绘制顺序改变操作目标。
func (g *gallery) cardActive(c ui.C, item *OnlineItem, ids ...gfx.ID) bool {
	hovered := slices.Contains(ids, c.Canvas().Hovered())
	if !hovered && !slices.Contains(ids, c.Canvas().Focused()) {
		return false
	}
	if item != nil && (hovered || g.shortcutTarget == nil) {
		g.shortcutTarget = item
	}
	return true
}

func (g *gallery) runShortcut(action shortcutAction) {
	item := g.shortcutTarget
	if g.detailPage != nil {
		if action == shortcutBack {
			g.backDiscoveryDetail()
			return
		}
		// 详情页始终操作当前壁纸，保留选择的分辨率。
		item = &g.detailPage.item
	}
	if item == nil || item.ID == "" {
		return
	}
	if item.localPath != "" {
		switch action {
		case shortcutPreview:
			g.previewLocalOnDesktop(picture{path: item.localPath, name: item.Title, isVideo: item.Type == 1})
		case shortcutWallpaper:
			g.startLocalWallpaper(item.localPath, item.Type == 1)
		}
		return
	}
	switch action {
	case shortcutPreview:
		g.previewOnDesktop(*item)
	case shortcutDownload, shortcutWallpaper:
		g.startOnlineDownload(*item, action == shortcutWallpaper)
	}
}
