package app

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var brandIcon = gfx.Icon{ViewBox: 24, Stroke: 1.9, Cap: gfx.CapRound, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
	gfx.MoveTo(3, 12), gfx.LineTo(3, 3), gfx.LineTo(9, 7), gfx.CubicTo(11, 6, 13, 6, 15, 7), gfx.LineTo(21, 3), gfx.LineTo(21, 12),
	gfx.CubicTo(24, 24, 0, 24, 3, 12), gfx.ClosePath(),
	gfx.MoveTo(8, 12), gfx.LineTo(8, 14), gfx.MoveTo(16, 12), gfx.LineTo(16, 14),
	gfx.MoveTo(11, 15), gfx.LineTo(12, 16), gfx.LineTo(13, 15),
}}

var rankFlameIcon = gfx.Icon{ViewBox: 24, Stroke: 1.7, Commands: []gfx.PathCommand{
	gfx.MoveTo(13, 2), gfx.CubicTo(15, 8, 21, 10, 20, 15), gfx.CubicTo(19, 24, 4, 24, 4, 14),
	gfx.CubicTo(4, 11, 6, 8, 8, 7), gfx.CubicTo(8, 10, 9, 11, 10, 12), gfx.CubicTo(13, 9, 14, 6, 13, 2), gfx.ClosePath(),
}}
var videoTabIcon = gfx.Icon{ViewBox: 24, Stroke: 1.7, Commands: []gfx.PathCommand{
	gfx.MoveTo(2, 6), gfx.LineTo(15, 6), gfx.LineTo(15, 18), gfx.LineTo(2, 18), gfx.ClosePath(),
	gfx.MoveTo(15, 10), gfx.LineTo(22, 6), gfx.LineTo(22, 18), gfx.LineTo(15, 14),
}}
var imageTabIcon = gfx.Icon{ViewBox: 24, Stroke: 1.7, Commands: []gfx.PathCommand{
	gfx.MoveTo(3, 4), gfx.LineTo(21, 4), gfx.LineTo(21, 20), gfx.LineTo(3, 20), gfx.ClosePath(),
	gfx.MoveTo(3, 17), gfx.LineTo(9, 11), gfx.LineTo(13, 15), gfx.LineTo(16, 12), gfx.LineTo(21, 17),
}}

func (g *gallery) workspacePage(c ui.C) {
	// 拖动期间保留经过的布局，反向拖回时直接复用已解码的封面。
	if !g.resizingCards() || g.thumbBytes > thumbnailBudget {
		clear(g.thumbVisible)
	}
	leading, trailing := c.TitlebarInsets()
	width := c.Bounds().Width - leading - trailing
	inlineNav, inlineSearch := width >= 600, width >= 820
	ui.Column(c).Fill().Children(func() {
		bar := ui.Row(c).FillWidth().Height(windowTitlebarHeight).Shrink(0).PadSides(0, trailing+8, 0, leading+20).Gap(10).Items(ui.Center)
		applyAuroraGradient(bar, c.Theme()).Children(func() {
			ui.Row(c).Height(windowTitlebarHeight).Items(ui.Center).Gap(6).MovesWindow().Children(func() {
				ui.Icon(c, brandIcon).Size(23, 23).Color(c.Theme().Primary)
				ui.Text(c, "Deskitty").FontSize(16).Bold()
			})
			if inlineNav {
				g.workspaceTabs(c)
			}
			ui.Row(c).Grow(1).Height(windowTitlebarHeight).MovesWindow()
			if inlineSearch {
				g.searchInputBar(c)
			}
			if g.openSettings != nil && ui.Button(c, tr("设置")).IconOnly().Icon(settingsIcon).Ghost().Size(36, 36).Tooltip(tr("设置")).Clicked() {
				g.application.Post(g.openSettings)
			}
		})
		ui.Column(c).Fill().PadSides(8, 20, 12, 20).Gap(12).Children(func() {
			if !inlineNav {
				ui.Flow(c).FillWidth().Gap(6).LineGap(4).Children(func() { g.workspaceTabs(c) })
			}
			if !inlineSearch {
				ui.Row(c).FillWidth().Gap(6).Children(func() {
					ui.Spacer(c).Grow(1)
					g.searchInputBar(c)
				})
			}
			g.workspaceContent(c)
		})
	})
	g.deleteDialog(c)
	g.drawWallpaperInfo(c)
	g.dispatchThumbnails()
	if g.thumbBytes > thumbnailBudget {
		g.trimThumbnails(thumbnailBudget)
	}
}

func (g *gallery) workspaceTabs(c ui.C) {
	for _, entry := range []struct {
		label string
		tab   int
	}{{tr("动态壁纸"), 1}, {tr("静态壁纸"), 2}, {tr("本地目录"), 0}} {
		button := ui.Button(c, entry.label).Ghost().FontSize(14).PadX(10).Radius(10)
		switch entry.tab {
		case 1:
			button.Icon(videoTabIcon)
		case 2:
			button.Icon(imageTabIcon)
		}
		if g.tab == entry.tab && g.searchPage == nil {
			p := c.Theme()
			button.Color(p.Primary).Background(p.Background.Mix(p.Primary, .12)).Bold()
		}
		if button.Clicked() {
			g.switchTab(entry.tab)
		}
	}
}

func (g *gallery) workspaceContent(c ui.C) {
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
		g.discoveryCategories(c, &g.feeds[g.tab])
	}
	if g.status != "" {
		ui.Wrap(c, g.status).Muted()
	}
	if g.tab == 0 {
		if len(g.pictures) > 0 {
			g.localCards(c)
		} else if g.scanning {
			ui.Text(c, tr("正在扫描目录…"))
		} else {
			ui.Text(c, tr("选择包含图片或视频的目录。"))
		}
	} else {
		g.onlineCards(c)
	}
}
