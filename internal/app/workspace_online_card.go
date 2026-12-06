package app

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func (g *gallery) onlineCard(c ui.C, item OnlineItem, width float32) {
	g.onlineCardIn(c, item, width, "feed")
}

func (g *gallery) onlineCardIn(c ui.C, item OnlineItem, width float32, scope string) {
	key := "online:" + item.ID
	instance := scope + ":" + key
	card := g.coverCard(c, instance, gfx.Item(g.cardIndex(instance)+1), item.Title, width, g.thumbnails[key], item.Type == 1, g.wallpaperState(item.ID), func() {
		g.startOnlineDownload(item, true)
	}, func() {
		g.previewOnDesktop(item)
	})
	if card.Clicked() {
		g.openDiscoveryDetail(item)
	}
	g.onlineCardMenu(c, card, item)
	g.scheduleThumbnail(thumbnailJob{key: key, path: key, item: &item})
}

func (g *gallery) onlineCardMenu(c ui.C, card ui.Box, item OnlineItem) {
	ui.ContextMenu(c, card, func(menu *ui.MenuItems) {
		if menu.Item("预览").Clicked() {
			g.requestOnlinePreview(item)
		}
		if desktopPreviewLabel != "预览" && menu.Item(desktopPreviewLabel).Clicked() {
			g.previewOnDesktop(item)
		}
		action := "设为静态壁纸"
		if item.Type == 1 {
			action = "设为动态壁纸"
		}
		if menu.Item(action).Clicked() {
			g.startOnlineDownload(item, true)
		}
		g.favoriteMenuItem(menu, item)
		if menu.Item("下载").Clicked() {
			g.startOnlineDownload(item, false)
		}
		if menu.Item("详情").Clicked() {
			g.openWallpaperInfo(item)
		}
	})
}

func (g *gallery) favoriteMenuItem(menu *ui.MenuItems, item OnlineItem) {
	label := "加入收藏"
	if g.favorites != nil && g.favorites.Contains(item.ID) {
		label = "取消收藏"
	}
	if menu.Item(label).Clicked() {
		g.toggleFavorite(item)
	}
}
