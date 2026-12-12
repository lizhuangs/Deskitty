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
	"aurora", "mint", "linen", "plum", "berry", "porcelain",
	"blueprint", "taxicab", "cabaret", "signal", "terminal", "ultraviolet",
}

func (theme windowTheme) label() string {
	switch theme {
	case "blueprint":
		return tr("轨道夜航")
	case "taxicab":
		return tr("雾面钛银")
	case "cabaret":
		return tr("碳纤维")
	case "signal":
		return tr("电子墨水")
	case "terminal":
		return tr("磷光终端")
	case "ultraviolet":
		return tr("紫电霓虹")
	case "aurora":
		return tr("极光渐变")
	case "mint":
		return tr("薄荷微风")
	case "linen":
		return tr("亚麻")
	case "plum":
		return tr("青梅")
	case "berry":
		return tr("莓果")
	case "porcelain":
		return tr("青瓷")
	case "dark":
		return tr("深色")
	case "ocean":
		return tr("海蓝")
	case "forest":
		return tr("森林")
	case "lavender":
		return tr("薰衣草")
	case "sakura":
		return tr("樱花")
	case "amber":
		return tr("琥珀")
	case "terracotta":
		return tr("赤陶")
	case "graphite":
		return tr("石墨")
	default:
		return tr("浅色")
	}
}

func (theme windowTheme) palette() gfx.Theme {
	palette := gfx.LightTheme()
	switch theme {
	case "blueprint":
		palette = gfx.DarkTheme()
		palette.Background = gfx.RGB24(0x1b293e)
		palette.Card = gfx.RGB24(0x23344c)
		palette.Muted = gfx.RGB24(0x30425b)
		palette.Primary = gfx.RGB24(0x9fc5fa)
	case "taxicab":
		palette.Background = gfx.RGB24(0xe9edf1)
		palette.Card = gfx.RGB24(0xf9fbfd)
		palette.Muted = gfx.RGB24(0xdbe2e8)
		palette.Primary = gfx.RGB24(0x41586d)
	case "cabaret":
		palette = gfx.DarkTheme()
		palette.Background = gfx.RGB24(0x242427)
		palette.Card = gfx.RGB24(0x302f32)
		palette.Muted = gfx.RGB24(0x3c3938)
		palette.Primary = gfx.RGB24(0xe0bb88)
	case "signal":
		palette.Background = gfx.RGB24(0xeeeeea)
		palette.Card = gfx.RGB24(0xfcfcf8)
		palette.Muted = gfx.RGB24(0xe2e3dc)
		palette.Primary = gfx.RGB24(0x384137)
	case "terminal":
		palette = gfx.DarkTheme()
		palette.Background = gfx.RGB24(0x101e1a)
		palette.Card = gfx.RGB24(0x162b24)
		palette.Muted = gfx.RGB24(0x20392f)
		palette.Primary = gfx.RGB24(0x7cdda5)
	case "ultraviolet":
		palette = gfx.DarkTheme()
		palette.Background = gfx.RGB24(0x211933)
		palette.Card = gfx.RGB24(0x302441)
		palette.Muted = gfx.RGB24(0x42305b)
		palette.Primary = gfx.RGB24(0xdcabff)
	case "aurora":
		palette.Background = gfx.RGB24(0xeeefff)
		palette.Card = gfx.RGB24(0xfafaff)
		palette.Muted = gfx.RGB24(0xd5d4ff)
		palette.Primary = gfx.RGB24(0x504393)
	case "mint":
		palette.Background = gfx.RGB24(0xe9faf3)
		palette.Card = gfx.RGB24(0xf8fffb)
		palette.Muted = gfx.RGB24(0xcdefe1)
		palette.Primary = gfx.RGB24(0x246852)
	case "linen":
		palette.Background = gfx.RGB24(0xf4efe6)
		palette.Card = gfx.RGB24(0xfffcf6)
		palette.Muted = gfx.RGB24(0xe6ddcc)
		palette.Primary = gfx.RGB24(0x71583b)
	case "plum":
		palette.Background = gfx.RGB24(0xf2f5e6)
		palette.Card = gfx.RGB24(0xfcfff1)
		palette.Muted = gfx.RGB24(0xe2ebce)
		palette.Primary = gfx.RGB24(0x52691e)
	case "berry":
		palette.Background = gfx.RGB24(0xf4e8f0)
		palette.Card = gfx.RGB24(0xfff8fc)
		palette.Muted = gfx.RGB24(0xe8d3e2)
		palette.Primary = gfx.RGB24(0x782858)
	case "porcelain":
		palette.Background = gfx.RGB24(0xe6f1f0)
		palette.Card = gfx.RGB24(0xf8fdfc)
		palette.Muted = gfx.RGB24(0xcde1df)
		palette.Primary = gfx.RGB24(0x386664)
	case "dark":
		palette = gfx.DarkTheme()
		palette.Background = gfx.RGB24(0x16191f)
		palette.Card = gfx.RGB24(0x20242c)
		palette.Muted = gfx.RGB24(0x2b303b)
		palette.Primary = gfx.RGB24(0x91b9ff)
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
		palette.Primary = gfx.RGB24(0x903f2b)
	case "graphite":
		palette = gfx.DarkTheme()
		palette.Background = gfx.RGB24(0x222831)
		palette.Card = gfx.RGB24(0x2a323d)
		palette.Muted = gfx.RGB24(0x343e4b)
		palette.Primary = gfx.RGB24(0xaac7e5)
	default:
		palette.Background = gfx.RGB24(0xf6f8fc)
		palette.Muted = gfx.RGB24(0xeaf0f8)
		palette.Primary = gfx.RGB24(0x204bc3)
	}
	// 浅色强调按钮使用深色文字，同步设置文本选区和弹层的前景色。
	if palette.Background.Green < palette.Foreground.Green {
		palette.Foreground = gfx.RGB24(0xf4f6fb)
		palette.PrimaryForeground = gfx.RGB24(0x101722)
	} else {
		palette.Foreground = gfx.RGB24(0x202735)
		palette.PrimaryForeground = gfx.RGB24(0xffffff)
	}
	palette.MutedForeground = palette.Foreground.Mix(palette.Muted, .23)
	palette.CardForeground = palette.Foreground
	palette.CardElevated = palette.Card.Mix(palette.Foreground, .035)
	palette.Popover = palette.Card
	palette.PopoverForeground = palette.Foreground
	palette.Secondary = palette.Card.Mix(palette.Primary, .10)
	palette.SecondaryForeground = palette.Foreground
	palette.Accent = palette.Card.Mix(palette.Primary, .16)
	palette.AccentForeground = palette.Foreground
	palette.Hover = palette.Card.Mix(palette.Primary, .08)
	palette.Border = palette.Card.Mix(palette.Foreground, .18)
	palette.Input = palette.Card.Mix(palette.Foreground, .27)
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
			Minimize: tr("最小化"), Maximize: tr("最大化"), Restore: tr("还原"), CloseName: tr("关闭"),
		}
	}
}

func applyAuroraGradient(box ui.Box, palette *gfx.Theme) ui.Box {
	if palette.Background == gfx.RGB24(0xeeefff) {
		return box.Gradient(ui.ToRight, palette.Muted, gfx.RGB24(0xbceee2))
	}
	return box
}

func windowTitlebar(c ui.C, title string, actions func()) {
	leading, trailing := c.TitlebarInsets()
	bar := ui.Row(c).Height(windowTitlebarHeight).Shrink(0).
		PadSides(0, trailing+10, 0, leading+10).Gap(8).
		Items(ui.Center).Background(c.Theme().Muted)
	applyAuroraGradient(bar, c.Theme()).Children(func() {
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
		g.page(c)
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
					applyAuroraGradient(ui.Row(c).FillWidth().Height(12).Radius(3).Background(p.Muted), &p)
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
