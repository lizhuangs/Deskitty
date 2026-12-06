package app

import "github.com/vivaui/viva/ui"

func (g *gallery) workspacePage(c ui.C) {
	leading, trailing := c.TitlebarInsets()
	width := c.Bounds().Width - leading - trailing
	inlineNav, inlineSearch := width >= 450, width >= 720
	ui.Column(c).Fill().Children(func() {
		bar := ui.Row(c).FillWidth().Height(windowTitlebarHeight).Shrink(0).PadSides(0, trailing+8, 0, leading+16).Gap(6).Items(ui.Center)
		applyAuroraGradient(bar, c.Theme()).Children(func() {
			ui.Row(c).Height(windowTitlebarHeight).Items(ui.Center).MovesWindow().Children(func() {
				ui.Text(c, "Deskitty")
			})
			if inlineNav {
				g.workspaceTabs(c)
			}
			ui.Row(c).Grow(1).Height(windowTitlebarHeight).MovesWindow()
			if inlineSearch {
				g.searchInputBar(c)
			}
			if g.openSettings != nil && ui.Button(c, "设置").IconOnly().Icon(settingsIcon).Ghost().Size(36, 36).Tooltip("设置").Clicked() {
				g.application.Post(g.openSettings)
			}
		})
		ui.Column(c).Fill().PadSides(8, 20, 12, 20).Gap(8).Children(func() {
			if !inlineNav {
				ui.Row(c).Gap(6).Children(func() { g.workspaceTabs(c) })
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
}

func (g *gallery) workspaceTabs(c ui.C) {
	for _, entry := range []struct {
		label string
		tab   int
	}{{"动态壁纸", 1}, {"静态壁纸", 2}, {"本地目录", 0}} {
		button := ui.Button(c, entry.label).Radius(16)
		if g.tab != entry.tab || g.searchPage != nil {
			button.Ghost()
		}
		if button.Clicked() {
			g.switchTab(entry.tab)
		}
	}
}

func (g *gallery) workspaceContent(c ui.C) {
	if g.dynamic != nil && ui.Button(c, "停止动态壁纸").Disabled(g.applying).Clicked() {
		g.intent++
		g.stopDynamicWallpaper()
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
			ui.Column(c).Grow(1)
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
}
