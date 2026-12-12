package app

import (
	"slices"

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
	}, &item, key)
	if card.Clicked() {
		g.openDiscoveryDetail(item)
	}
	g.onlineCardMenu(c, card, item, scope)
	g.scheduleThumbnail(thumbnailJob{key: key, path: key, item: &item, limit: thumbnailLimit(width * c.Canvas().PixelScale())})
}

func (g *gallery) onlineCardMenu(c ui.C, card ui.Box, item OnlineItem, scope string) {
	ui.ContextMenu(c, card, func(menu *ui.MenuItems) {
		if menu.Item(tr("预览")).Clicked() {
			g.requestOnlinePreview(item)
		}
		if desktopPreviewLabel != "预览" && menu.Item(tr(desktopPreviewLabel)).Clicked() {
			g.previewOnDesktop(item)
		}
		action := tr("设为静态壁纸")
		if item.Type == 1 {
			action = tr("设为动态壁纸")
		}
		if menu.Item(action).Clicked() {
			g.startOnlineDownload(item, true)
		}
		g.favoriteMenuItem(menu, item)
		if (scope == "home-list" || scope == "home-hero") && menu.Item(tr("不感兴趣")).Clicked() {
			g.dislikeHomeItem(item.ID, scope == "home-hero")
		}
		if menu.Item(tr("下载")).Clicked() {
			g.startOnlineDownload(item, false)
		}
		if menu.Item(tr("详情")).Clicked() {
			g.openWallpaperInfo(item)
		}
	})
}

func (g *gallery) dislikeHomeItem(id string, hero bool) {
	feed := &g.feeds[g.tab]
	if id == "" || g.client == nil || feed.dislikesPending[id] {
		return
	}
	if feed.dislikesPending == nil {
		feed.dislikesPending = make(map[string]bool)
	}
	feed.dislikesPending[id] = true
	scene := 1
	if hero {
		scene = 5
	} else if feed.category != 0 {
		scene = 3
	}
	go func() {
		err := g.client.reportBehavior(g.lifetime, []string{id}, 6, scene)
		g.post(func() {
			delete(feed.dislikesPending, id)
			if err != nil {
				g.status = tr("操作失败，请稍后重试")
				return
			}
			match := func(item OnlineItem) bool { return item.ID == id }
			feed.items = slices.DeleteFunc(feed.items, match)
			h := &feed.discovery
			h.heroes = slices.DeleteFunc(h.heroes, match)
			h.hero = min(h.hero, max(0, len(feed.carouselItems())-1))
			g.status = tr("已减少此类推荐")
		})
	}()
}

func (g *gallery) favoriteMenuItem(menu *ui.MenuItems, item OnlineItem) {
	label := tr("加入收藏")
	if g.favorites != nil && g.favorites.Contains(item.ID) {
		label = tr("取消收藏")
	}
	if menu.Item(label).Clicked() {
		g.toggleFavorite(item, true)
	}
}
