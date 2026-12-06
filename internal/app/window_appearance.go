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

var settingsIcon = gfx.Icon{
	ViewBox: 24, Stroke: 1.7, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(10, 2), gfx.LineTo(14, 2), gfx.LineTo(14.6, 5), gfx.LineTo(16, 5.8),
		gfx.LineTo(19, 5), gfx.LineTo(21, 8.5), gfx.LineTo(18.8, 10.6), gfx.LineTo(18.8, 13.4),
		gfx.LineTo(21, 15.5), gfx.LineTo(19, 19), gfx.LineTo(16, 18.2), gfx.LineTo(14.6, 19),
		gfx.LineTo(14, 22), gfx.LineTo(10, 22), gfx.LineTo(9.4, 19), gfx.LineTo(8, 18.2),
		gfx.LineTo(5, 19), gfx.LineTo(3, 15.5), gfx.LineTo(5.2, 13.4), gfx.LineTo(5.2, 10.6),
		gfx.LineTo(3, 8.5), gfx.LineTo(5, 5), gfx.LineTo(8, 5.8), gfx.LineTo(9.4, 5), gfx.ClosePath(),
		gfx.MoveTo(15.5, 12), gfx.CubicTo(15.5, 16.7, 8.5, 16.7, 8.5, 12),
		gfx.CubicTo(8.5, 7.3, 15.5, 7.3, 15.5, 12), gfx.ClosePath(),
	},
}

func (t *desktopTray) windowPage(config *app.Config) ui.PageConfig {
	g := t.gallery
	configureWindowAppearance(config, &t.palette)
	return ui.PageConfig{Theme: &t.palette, View: func(c ui.C) {
		ui.Column(c).Fill().Children(func() {
			windowTitlebar(c, config.Title, func() {
				if g.openSettings != nil && ui.Button(c, "设置").IconOnly().Icon(settingsIcon).Ghost().Size(36, 36).Tooltip("设置").Clicked() {
					g.application.Post(g.openSettings)
				}
			})
			g.page(c)
		})
	}}
}

func (t *desktopTray) themePreviews(c ui.C) {
	for offset := 0; offset < len(windowThemes); offset += 3 {
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			for i, theme := range windowThemes[offset:min(offset+3, len(windowThemes))] {
				p := theme.palette()
				selected := theme == t.theme
				border := c.Theme().Border
				if selected {
					border = c.Theme().Foreground
				}
				card := ui.Column(c).Width(0).Grow(1).Radius(8).Pad(6).Gap(4).
					Background(c.Theme().Background).Border(1, border).
					Hit(gfx.Item(offset+i+1), theme.label())
				card.Children(func() {
					ui.Row(c).FillWidth().Height(12).Radius(3).Background(p.Muted)
					ui.Row(c).FillWidth().Height(28).Radius(4).Pad(6).Gap(5).Items(ui.Center).Background(p.Card).Children(func() {
						ui.Spacer(c).Width(20).Height(10).Radius(3).Background(p.Primary)
						ui.Spacer(c).Grow(1).Height(4).Radius(2).Background(p.Muted)
					})
					label := theme.label()
					if selected {
						label += " ✓"
					}
					ui.Text(c, label).Color(c.Theme().Foreground)
				})
				if card.Clicked() && !selected {
					t.applyTheme(theme, t.saved)
				}
			}
		})
	}
}

func (t *desktopTray) applyTheme(theme windowTheme, saved *windowState) {
	t.theme = theme
	t.palette = theme.palette()
	if saved != nil {
		saved.mu.Lock()
		saved.geometry.Theme = t.theme
		saved.mu.Unlock()
	}
	t.gallery.wake.Invalidate()
	t.settingsWake.Invalidate()
}
