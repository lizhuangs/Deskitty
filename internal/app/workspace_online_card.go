package app

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func (g *gallery) onlineCard(c ui.C, item OnlineItem, width float32) {
	key := "online:" + item.ID
	card := ui.Column(c.Key(key)).Width(width).Gap(6).Pad(8).Radius(8).Background(c.Theme().Card)
	cardID := gfx.Item(g.cardIndex(key) + 1)
	applyID := gfx.Item(g.cardIndex("apply:"+key) + 1)
	card.Hit(cardID, "预览 "+item.Title)
	card.Children(func() {
		w := max(1, width-16)
		h := w * 9 / 16
		ui.Column(c).FillWidth().Height(h).Center().Children(func() {
			if bitmap := g.thumbnails[key]; bitmap.Pix != nil {
				showImage(c, bitmap, w, h)
			} else {
				ui.Text(c, "加载封面…").Muted()
			}
			ui.Row(c).Absolute().Left(0).Bottom(0).Width(w).Pad(4).Background(c.Theme().Card).Children(func() {
				ui.Text(c, item.Title).Bold().Ellipsis()
			})
		})
		label := "图片"
		if item.Type == 1 {
			label = "▶ 视频"
		}
		if g.favorites != nil && g.favorites.Contains(item.ID) {
			label += " · 已收藏"
		}
		if status, ok := g.downloadsState[item.ID]; ok {
			label += " · " + status.message
		}
		ui.Text(c, label).Ellipsis().Muted()
		resolution, size := resolutionLabel(item.Width, item.Height), g.mediaLabels[key]
		if resolution != "" && size != "" {
			thumbnailBadge(c, resolution+" · "+size, w)
		} else if resolution != "" || size != "" {
			thumbnailBadge(c, resolution+size, w)
		}
		hover := c.Canvas().Hovered()
		if hover == cardID || hover == applyID {
			if ui.Button(c, "设为壁纸").Hit(applyID, "设为壁纸 "+item.Title).Absolute().Right(8).Bottom(8).Clicked() {
				g.startOnlineDownload(item, true)
			}
		}
	})
	if card.Clicked() {
		g.openDiscoveryDetail(item)
	}
	ui.ContextMenu(c, card, func(menu *ui.MenuItems) {
		if menu.Item("预览").Clicked() {
			g.requestOnlinePreview(item)
		}
		action := "设为静态壁纸"
		if item.Type == 1 {
			action = "设为动态壁纸"
		}
		if menu.Item(action).Clicked() {
			g.startOnlineDownload(item, true)
		}
		favorite := "加入收藏"
		if g.favorites != nil && g.favorites.Contains(item.ID) {
			favorite = "取消收藏"
		}
		if menu.Item(favorite).Clicked() {
			g.toggleFavorite(item)
		}
		if menu.Item("下载").Clicked() {
			g.startOnlineDownload(item, false)
		}
	})
	g.scheduleThumbnail(thumbnailJob{key: key, path: key, item: &item})
}
