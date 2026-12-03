package main

import (
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const windowTitlebarHeight = 44

type windowTheme string

var windowThemes = []windowTheme{"light", "dark", "ocean", "forest"}

func (theme windowTheme) label() string {
	switch theme {
	case "dark":
		return "深色"
	case "ocean":
		return "海蓝"
	case "forest":
		return "森林"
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

func (g *gallery) windowPage(config *app.Config, saved *windowState) ui.PageConfig {
	selected := windowThemes[0]
	if saved != nil {
		for _, theme := range windowThemes {
			if theme == saved.geometry.Theme {
				selected = theme
				break
			}
		}
	}
	palette := selected.palette()
	config.WindowMode = app.WindowCustomTitlebar
	config.TitlebarHeight = windowTitlebarHeight
	config.WindowControls = func() app.WindowControlsStyle {
		return app.WindowControlsStyle{
			Foreground: palette.Foreground, Hover: palette.Hover,
			Minimize: "最小化", Maximize: "最大化", Restore: "还原", CloseName: "关闭",
		}
	}
	return ui.PageConfig{Theme: &palette, View: func(c ui.C) {
		ui.Column(c).Fill().Children(func() {
			leading, trailing := c.TitlebarInsets()
			ui.Row(c).Height(windowTitlebarHeight).Shrink(0).
				PadSides(0, trailing+10, 0, leading+10).Gap(8).
				Items(ui.Center).Background(c.Theme().Muted).Children(func() {
				ui.Row(c).Grow(1).Height(windowTitlebarHeight).Items(ui.Center).MovesWindow().Children(func() {
					ui.Text(c, config.Title).Ellipsis().Shrink(1)
				})
				previous := selected
				ui.Select(c, &selected, windowThemes, windowTheme.label).Width(96).Label("主题")
				if selected != previous {
					palette = selected.palette()
					if saved != nil {
						saved.mu.Lock()
						saved.geometry.Theme = selected
						saved.mu.Unlock()
					}
					g.wake.Invalidate()
				}
			})
			g.page(c)
		})
	}}
}
