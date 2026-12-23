package app

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// 深色背景上的文字和线条使用提亮的强调色，按钮填充仍沿用主题主色。
func workspaceAccent(p *gfx.Theme) gfx.Color {
	if p.Background.Green < p.Foreground.Green {
		return p.Primary.Mix(p.Foreground, .44)
	}
	return p.Primary
}

var favoriteIcon = gfx.Icon{ViewBox: 24, Stroke: 1.8, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
	gfx.MoveTo(12, 21), gfx.CubicTo(10, 19, 2, 13, 2, 8), gfx.CubicTo(2, 2, 9, 1, 12, 6), gfx.CubicTo(15, 1, 22, 2, 22, 8), gfx.CubicTo(22, 13, 14, 19, 12, 21), gfx.ClosePath(),
}}
var folderTabIcon = gfx.Icon{ViewBox: 24, Stroke: 1.7, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
	gfx.MoveTo(2, 5), gfx.LineTo(9, 5), gfx.LineTo(12, 8), gfx.LineTo(22, 8), gfx.LineTo(22, 20), gfx.LineTo(2, 20), gfx.ClosePath(),
}}
var layoutIcon = gfx.Icon{ViewBox: 24, Stroke: 1.7, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
	gfx.MoveTo(3, 3), gfx.LineTo(21, 3), gfx.LineTo(21, 21), gfx.LineTo(3, 21), gfx.ClosePath(),
	gfx.MoveTo(12, 3), gfx.LineTo(12, 21), gfx.MoveTo(3, 12), gfx.LineTo(21, 12),
}}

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
	g.shortcutTarget = nil
	// 拖动期间保留经过的布局，反向拖回时直接复用已解码的封面。
	if !g.resizingCards() || g.thumbBytes > thumbnailBudget {
		clear(g.thumbVisible)
	}
	leading, trailing := c.TitlebarInsets()
	width := c.Bounds().Width - leading - trailing
	// 预留两侧内边距、品牌图标及间距、设置按钮和拖动区域。
	reserved := float32(28+29+36+6*10+12) + c.Canvas().TextWidthWeight("Deskitty", 16, 700)
	for _, entry := range workspaceTabs {
		weight := float32(500)
		if g.tab == entry.tab && g.searchPage == nil {
			weight = 700
		}
		reserved += 44 + c.Canvas().TextWidthWeight(tr(entry.label), 14, weight)
	}
	searchWidth := min(float32(210), width-reserved)
	tabPadding := float32(10)
	if searchWidth < 150 {
		tabPadding = 6
		searchWidth += 2 * (10 - tabPadding) * float32(len(workspaceTabs))
	}
	inlineNav := width >= 630
	inlineSearch := inlineNav && searchWidth >= 112
	ui.Column(c).Fill().Children(func() {
		bar := ui.Row(c).FillWidth().Height(windowTitlebarHeight).Shrink(0).PadSides(0, trailing+8, 0, leading+20).Gap(10).Items(ui.Center)
		applyAuroraGradient(bar, c.Theme()).Children(func() {
			ui.Row(c).Height(windowTitlebarHeight).Items(ui.Center).Gap(6).MovesWindow().Children(func() {
				ui.Icon(c, brandIcon).Size(23, 23).Color(workspaceAccent(c.Theme()))
				ui.Text(c, "Deskitty").FontSize(16).Bold()
			})
			if inlineNav {
				g.workspaceTabs(c, tabPadding)
			}
			ui.Row(c).Grow(1).Height(windowTitlebarHeight).MovesWindow()
			if inlineSearch {
				g.searchInputBar(c, searchWidth)
			}
			if g.openSettings != nil && ui.Button(c, tr("设置")).IconOnly().Icon(settingsIcon).Ghost().Size(36, 36).Tooltip(tr("设置")).Clicked() {
				g.application.Post(g.openSettings)
			}
		})
		ui.Column(c).Fill().PadSides(8, 20, 12, 20).Gap(12).Children(func() {
			if !inlineNav {
				ui.Flow(c).FillWidth().Gap(6).LineGap(4).Children(func() { g.workspaceTabs(c, 10) })
			}
			if !inlineSearch {
				ui.Row(c).FillWidth().Gap(6).Children(func() {
					ui.Spacer(c).Grow(1)
					g.searchInputBar(c, min(float32(210), c.Bounds().Width-40))
				})
			}
			g.workspaceContent(c)
		})
	})
	g.deleteDialog(c)
	g.drawWallpaperInfo(c)
	g.workspaceShortcuts(c)
	g.dispatchThumbnails()
	if g.thumbBytes > thumbnailBudget {
		g.trimThumbnails(thumbnailBudget)
	}
}

var workspaceTabs = [...]struct {
	label string
	tab   int
}{{"动态壁纸", 1}, {"静态壁纸", 2}, {"本地目录", 0}}

func (g *gallery) workspaceTabs(c ui.C, padding float32) {
	for _, entry := range workspaceTabs {
		button := ui.Button(c, tr(entry.label)).Ghost().FontSize(14).PadX(padding).Radius(10)
		button.Color(c.Theme().Foreground.Mix(c.Theme().Background, .20))
		switch entry.tab {
		case 0:
			button.Icon(folderTabIcon)
		case 1:
			button.Icon(videoTabIcon)
		case 2:
			button.Icon(imageTabIcon)
		}
		if g.tab == entry.tab && g.searchPage == nil {
			p := c.Theme()
			accent := workspaceAccent(p)
			button.Color(accent).Background(p.Background.Mix(accent, .14)).Bold()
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
			feedStatus(c, tr("正在扫描目录…"), true)
		} else {
			workspaceEmpty(c, folderTabIcon, tr("选择包含图片或视频的目录。"))
		}
	} else {
		g.onlineCards(c)
	}
}
