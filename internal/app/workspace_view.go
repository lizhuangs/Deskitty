package app

import (
	"fmt"
	"github.com/vivaui/viva/ui"
)

func (g *gallery) workspacePage(c ui.C) {
	ui.Column(c).Fill().Pad(20).Gap(10).Children(func() {
		wide := c.Bounds().Width >= 720
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			for _, entry := range []struct {
				label string
				tab   int
			}{{"动态壁纸", 1}, {"静态壁纸", 2}, {"本地目录", 0}} {
				button := ui.Button(c, entry.label)
				if g.tab != entry.tab || g.searchPage != nil {
					button.Outline()
				}
				if button.Clicked() {
					g.switchTab(entry.tab)
				}
			}
			if g.dynamic != nil && ui.Button(c, "停止动态壁纸").Disabled(g.applying).Clicked() {
				g.intent++
				g.stopDynamicWallpaper()
			}
			if wide {
				g.searchInputBar(c)
			}
		})
		if !wide {
			ui.Row(c).FillWidth().Gap(6).Children(func() { g.searchInputBar(c) })
		}
		g.searchSuggestions(c)
		if g.detailPage != nil {
			g.discoveryDetailPage(c)
			return
		}
		if g.searchPage != nil {
			g.searchResultsPage(c)
			return
		}
		if g.tab == 0 {
			g.localToolbar(c)
		} else {
			g.onlineToolbar(c)
			ui.Row(c).Gap(10).Items(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("已加载 %d 个", len(g.onlineItems(g.tab)))).Grow(1).Muted()
				ui.Text(c, "卡片大小")
				ui.Slider(c, &g.cardSize).Range(30, 100).Step(5).Width(130).Label("卡片大小")
			})
		}
		if g.status != "" {
			ui.Wrap(c, g.status).Muted()
		}
		if g.tab == 0 {
			if len(g.pictures) > 0 {
				g.localCards(c)
			} else if g.scanning {
				ui.Text(c, "正在扫描目录…")
			} else {
				ui.Text(c, "选择包含图片或视频的目录。")
			}
		} else {
			g.onlineCards(c)
		}
	})
	g.deleteDialog(c)
	g.drawWallpaperInfo(c)
}
