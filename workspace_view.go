package main

import (
	"fmt"
	"github.com/vivaui/viva/ui"
)

func (g *gallery) workspacePage(c ui.C) {
	ui.Column(c).Fill().Pad(20).Gap(10).Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			for _, entry := range []struct {
				label string
				tab   int
			}{{"动态壁纸", 1}, {"静态壁纸", 2}, {"本地目录", 0}} {
				button := ui.Button(c, entry.label)
				if g.tab != entry.tab {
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
		})
		if g.tab == 0 {
			g.localToolbar(c)
		} else {
			g.onlineToolbar(c)
		}
		ui.Row(c).Gap(10).Items(ui.Center).Children(func() {
			if g.tab == 0 {
				label := "大小：从大到小"
				if g.ascending {
					label = "大小：从小到大"
				}
				if ui.Button(c, label).Outline().Clicked() {
					g.ascending = !g.ascending
					g.persistPreferences()
				}
				ui.Text(c, fmt.Sprintf("%d 个素材", len(g.pictures))).Grow(1).Muted()
			} else {
				ui.Text(c, fmt.Sprintf("已加载 %d 个", len(g.onlineItems(g.tab)))).Grow(1).Muted()
			}
			ui.Text(c, "卡片大小")
			ui.Slider(c, &g.cardSize).Range(30, 100).Step(10).Width(130).Label("卡片大小")
		})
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
}

func (g *gallery) localToolbar(c ui.C) {
	ui.Row(c).Items(ui.Center).Gap(8).Children(func() {
		if ui.Button(c, "选择目录…").Clicked() {
			g.requestDirectory()
		}
		if ui.Button(c, "刷新").Clicked() {
			g.refreshLocal()
		}
		if ui.Button(c, "目录管理").Clicked() {
			g.directoryManager = !g.directoryManager
		}
		ui.Text(c, g.directory).Grow(1).Ellipsis().Muted()
	})
	ui.Row(c).Gap(8).Children(func() {
		for i, label := range []string{"全部", "图片", "视频"} {
			button := ui.Button(c, label)
			if i != g.filter {
				button.Outline()
			}
			if button.Clicked() {
				g.filter = i
				g.persistPreferences()
			}
		}
		if g.library != nil {
			ui.Text(c, "自动刷新：最后选择的目录").Muted()
		}
	})
	if g.libraryStatus != "" {
		ui.Wrap(c, g.libraryStatus).Muted()
	}
	if g.directoryManager {
		g.directoryControls(c)
	}
}
