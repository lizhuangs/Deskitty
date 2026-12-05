package app

import (
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const windowTitlebarHeight = 44

type windowTheme string

var windowThemes = []windowTheme{
	"light", "dark", "ocean", "forest",
	"lavender", "sakura", "amber", "terracotta", "graphite",
}

func (theme windowTheme) label() string {
	switch theme {
	case "dark":
		return "深色"
	case "ocean":
		return "海蓝"
	case "forest":
		return "森林"
	case "lavender":
		return "薰衣草"
	case "sakura":
		return "樱花"
	case "amber":
		return "琥珀"
	case "terracotta":
		return "赤陶"
	case "graphite":
		return "石墨"
	default:
		return "浅色"
	}
}

func (theme windowTheme) palette() gfx.Theme {
	palette := gfx.LightTheme()
	switch theme {
	case "dark":
		return gfx.DarkTheme()
	case "ocean":
		palette.Background = gfx.RGB24(0xe8f3fa)
		palette.Card = gfx.RGB24(0xf6fbff)
		palette.Muted = gfx.RGB24(0xd8eaf5)
		palette.Primary = gfx.RGB24(0x12618c)
	case "forest":
		palette.Background = gfx.RGB24(0xeaf3e8)
		palette.Card = gfx.RGB24(0xf6fbf4)
		palette.Muted = gfx.RGB24(0xdcebd8)
		palette.Primary = gfx.RGB24(0x29633f)
	case "lavender":
		palette.Background = gfx.RGB24(0xf0ebfa)
		palette.Card = gfx.RGB24(0xfcf8ff)
		palette.Muted = gfx.RGB24(0xe5dcf6)
		palette.Primary = gfx.RGB24(0x604093)
	case "sakura":
		palette.Background = gfx.RGB24(0xfcecf2)
		palette.Card = gfx.RGB24(0xfff7fa)
		palette.Muted = gfx.RGB24(0xf5dae6)
		palette.Primary = gfx.RGB24(0x943d68)
	case "amber":
		palette.Background = gfx.RGB24(0xfff4dc)
		palette.Card = gfx.RGB24(0xfffbef)
		palette.Muted = gfx.RGB24(0xf9e7bd)
		palette.Primary = gfx.RGB24(0x825407)
	case "terracotta":
		palette.Background = gfx.RGB24(0xf8e9e2)
		palette.Card = gfx.RGB24(0xfff7f2)
		palette.Muted = gfx.RGB24(0xf1d9cb)
		palette.Primary = gfx.RGB24(0x984630)
	case "graphite":
		palette = gfx.DarkTheme()
		palette.Background = gfx.RGB24(0x222831)
		palette.Card = gfx.RGB24(0x2a323d)
		palette.Muted = gfx.RGB24(0x343e4b)
		palette.Primary = gfx.RGB24(0xaac7e5)
		palette.PrimaryForeground = gfx.RGB24(0x1c2430)
	default:
		return palette
	}
	palette.Popover = palette.Card
	palette.Secondary = palette.Muted
	palette.Accent = palette.Muted
	palette.Hover = palette.Muted
	palette.Border = palette.Muted
	palette.Ring = palette.Primary
	palette.Selection = palette.Primary
	palette.SelectionForeground = palette.PrimaryForeground
	return palette
}

func initialWindowTheme(saved *windowState) windowTheme {
	if saved != nil {
		for _, theme := range windowThemes {
			if theme == saved.geometry.Theme {
				return theme
			}
		}
	}
	return windowThemes[0]
}

func configureWindowAppearance(config *app.Config, palette *gfx.Theme) {
	config.WindowMode = app.WindowCustomTitlebar
	config.TitlebarHeight = windowTitlebarHeight
	config.WindowControls = func() app.WindowControlsStyle {
		return app.WindowControlsStyle{
			Foreground: palette.Foreground, Hover: palette.Hover,
			Minimize: "最小化", Maximize: "最大化", Restore: "还原", CloseName: "关闭",
		}
	}
}

func windowTitlebar(c ui.C, title string, actions func()) {
	leading, trailing := c.TitlebarInsets()
	ui.Row(c).Height(windowTitlebarHeight).Shrink(0).
		PadSides(0, trailing+10, 0, leading+10).Gap(8).
		Items(ui.Center).Background(c.Theme().Muted).Children(func() {
		ui.Row(c).Grow(1).Height(windowTitlebarHeight).Items(ui.Center).MovesWindow().Children(func() {
			ui.Text(c, title).Ellipsis().Shrink(1)
		})
		if actions != nil {
			actions()
		}
	})
}

func (t *desktopTray) windowPage(config *app.Config, saved *windowState) ui.PageConfig {
	g := t.gallery
	configureWindowAppearance(config, &t.palette)
	return ui.PageConfig{Theme: &t.palette, View: func(c ui.C) {
		ui.Column(c).Fill().Children(func() {
			windowTitlebar(c, config.Title, func() {
				if g.openSettings != nil && ui.Button(c, "设置").Outline().Clicked() {
					g.application.Post(g.openSettings)
				}
				t.themeSelector(c, saved)
			})
			g.page(c)
		})
	}}
}

func (t *desktopTray) themeSelector(c ui.C, saved *windowState) {
	previous := t.theme
	ui.Select(c, &t.theme, windowThemes, windowTheme.label).Width(96).Label("主题")
	if t.theme != previous {
		t.palette = t.theme.palette()
		if saved != nil {
			saved.mu.Lock()
			saved.geometry.Theme = t.theme
			saved.mu.Unlock()
		}
		t.gallery.wake.Invalidate()
		t.settingsWake.Invalidate()
	}
}
