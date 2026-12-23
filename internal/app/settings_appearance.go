package app

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var rotationIcon = gfx.Icon{ViewBox: 24, Stroke: 1.8, Cap: gfx.CapRound, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
	gfx.MoveTo(3, 10), gfx.CubicTo(5, 2, 15, 1, 20, 8), gfx.MoveTo(20, 3), gfx.LineTo(20, 8), gfx.LineTo(15, 8),
	gfx.MoveTo(21, 14), gfx.CubicTo(19, 22, 9, 23, 4, 16), gfx.MoveTo(4, 21), gfx.LineTo(4, 16), gfx.LineTo(9, 16),
}}
var languageIcon = gfx.Icon{ViewBox: 24, Stroke: 1.7, Commands: []gfx.PathCommand{
	gfx.MoveTo(12, 2), gfx.CubicTo(25, 2, 25, 22, 12, 22), gfx.CubicTo(-1, 22, -1, 2, 12, 2), gfx.ClosePath(),
	gfx.MoveTo(12, 2), gfx.CubicTo(6, 8, 6, 16, 12, 22), gfx.CubicTo(18, 16, 18, 8, 12, 2), gfx.ClosePath(),
	gfx.MoveTo(2, 12), gfx.LineTo(22, 12),
}}
var diagnosticsIcon = gfx.Icon{ViewBox: 24, Stroke: 1.8, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
	gfx.MoveTo(1, 12), gfx.LineTo(6, 12), gfx.LineTo(10, 3), gfx.LineTo(14, 21), gfx.LineTo(18, 12), gfx.LineTo(23, 12),
}}

func settingsCard(c ui.C) ui.Box {
	return ui.Column(c).FillWidth().Pad(14).Gap(12).Radius(12).Background(c.Theme().Card).Border(1, c.Theme().Border)
}

func settingsChoice(c ui.C, button ui.Box, selected bool) {
	p := c.Theme()
	hover := p.Hover
	if selected {
		button.Background(p.Secondary)
		hover = p.Accent
	}
	button.Hover(ui.Look{}.Background(hover)).Focus(ui.Look{}.Background(p.Accent)).Transition()
}

func settingsHeading(c ui.C, label string) {
	ui.Text(c, label).FontSize(20).Bold()
}

func (t *desktopTray) settingsSidebar(c ui.C) {
	entries := []struct {
		name string
		icon gfx.Icon
	}{
		{"壁纸切换", rotationIcon}, {"下载目录", folderTabIcon}, {"主题", layoutIcon}, {"语言", languageIcon},
		{"快捷键", keyboardIcon}, {"诊断", diagnosticsIcon}, {"高级", settingsIcon}, {"关于", brandIcon},
	}
	width := float32(140)
	for _, entry := range entries {
		width = max(width, c.Canvas().TextWidthWeight(tr(entry.name), 14, 600)+64)
	}
	p := c.Theme()
	height := min(float32(36), (c.Bounds().Height-windowTitlebarHeight-22-4*float32(len(entries)-1))/float32(len(entries)))
	ui.Column(c).Width(width).Shrink(0).FillHeight().PadSides(14, 8, 8, 8).Gap(4).Background(p.Card).Children(func() {
		for _, entry := range entries {
			name, label := entry.name, tr(entry.name)
			selected := t.settingsTab == name
			color := p.Foreground
			button := ui.Button(c.Key(name), "").Label(label).Ghost().FillWidth().Height(height).Radius(9).Pad(0)
			settingsChoice(c, button, selected)
			if selected {
				color = workspaceAccent(p)
			}
			button.Children(func() {
				ui.Row(c).Fill().Items(ui.Center).PadX(10).Gap(9).Children(func() {
					ui.Icon(c, entry.icon).Size(17, 17).Color(color)
					text := ui.Text(c, label).FontSize(14).Color(color)
					if selected {
						text.Bold()
					}
				})
			})
			if button.Clicked() && !selected {
				if t.settingsTab == "高级" {
					t.flushProxy()
				}
				t.settingsTab = name
				if name == "关于" && t.update.message == "" {
					t.checkRelease()
				}
			}
		}
	})
	ui.Column(c).Width(1).FillHeight().Background(p.Border)
}

func (t *desktopTray) themePreviews(c ui.C) {
	current := t.theme
	if current == "" {
		current = windowThemes[0]
	}
	ui.Wrap(c, fmt.Sprintf(tr("当前主题：%s"), current.label())).Muted()
	columns := 3
	if c.Bounds().Width < 660 {
		columns = 2
	} else if c.Bounds().Width >= 1220 {
		columns = 6
	}
	offset := 0
	for _, group := range []struct {
		title string
		size  int
	}{
		{tr("经典主题"), 3}, {tr("自然色彩"), 6}, {tr("柔和雅致"), 6}, {tr("个性科技"), 6},
	} {
		ui.Text(c, group.title).FontSize(15).Bold()
		end := offset + group.size
		cols := min(columns, group.size)
		for offset < end {
			ui.Row(c).FillWidth().Gap(10).Children(func() {
				for range cols {
					if offset >= end {
						ui.Spacer(c).Width(0).Grow(1)
						continue
					}
					theme := windowThemes[offset]
					offset++
					if themePreviewCard(c, theme, offset, theme == current) && theme != current {
						t.applyTheme(theme, t.saved)
					}
				}
			})
		}
	}
}

func themePreviewCard(c ui.C, theme windowTheme, index int, selected bool) bool {
	p := theme.palette()
	border := c.Theme().Border
	if selected {
		border = c.Theme().Primary
	}
	card := ui.Button(c.Key(string(theme)), "").Ghost().Width(0).Grow(1).Height(126).Radius(12).Pad(7).
		Background(c.Theme().Card).Border(1, border).Hit(gfx.Item(index), theme.label())
	highlight := ui.Look{}.Border(c.Theme().Primary).Shadow(gfx.ShadowSM).Background(c.Theme().Hover)
	card.Hover(highlight).Focus(highlight).Transition()
	if c.Canvas().TextWidthWeight(theme.label(), 13, 400) > 94 {
		card.Tooltip(theme.label())
	}
	card.Children(func() {
		ui.Column(c).Fill().Gap(6).Children(func() {
			themeMiniature(c, p)
			ui.Row(c).FillWidth().Height(22).PadX(3).Gap(5).Items(ui.Center).Children(func() {
				ui.Column(c).Size(9, 9).Radius(5).Background(p.Primary)
				ui.Text(c, theme.label()).FontSize(13).Width(0).Grow(1).Ellipsis()
				if selected {
					ui.Column(c).Size(18, 18).Radius(9).Center().Background(c.Theme().Primary).Children(func() {
						ui.Text(c, "✓").FontSize(12).Bold().Color(c.Theme().PrimaryForeground)
					})
				}
			})
		})
	})
	return card.Clicked()
}

// 用目标主题绘制缩小的导航、轮播、榜单和三列壁纸，不加载网络素材。
func themeMiniature(c ui.C, p gfx.Theme) {
	ui.Column(c).FillWidth().Height(82).Pad(5).Gap(4).Radius(7).Background(p.Background).Border(1, p.Border).Children(func() {
		applyAuroraGradient(ui.Row(c).FillWidth().Height(12).PadX(4).Gap(4).Items(ui.Center).Radius(3).Background(p.Muted), &p).Children(func() {
			ui.Column(c).Size(18, 6).Radius(3).Background(p.Primary)
			ui.Column(c).Size(14, 3).Radius(2).Background(p.MutedForeground)
			ui.Spacer(c).Grow(1)
			ui.Column(c).Size(28, 6).Radius(3).Background(p.Card)
		})
		ui.Row(c).FillWidth().Height(36).Gap(4).Children(func() {
			ui.Column(c).Width(0).Grow(2).FillHeight().Radius(4).Pad(5).Gap(3).Gradient(ui.ToBottomRight, p.Primary, p.Primary.Mix(p.Card, .45)).Children(func() {
				ui.Spacer(c).Grow(1)
				ui.Column(c).Size(31, 4).Radius(2).Background(p.PrimaryForeground)
				ui.Column(c).Size(17, 2).Radius(1).Background(p.PrimaryForeground)
			})
			ui.Column(c).Width(0).Grow(1).FillHeight().Radius(4).Pad(4).Gap(3).Background(p.Card).Children(func() {
				ui.Column(c).FillWidth().Height(12).Radius(2).Background(p.Primary.Mix(p.Card, .45))
				for range 2 {
					ui.Column(c).FillWidth().Height(4).Radius(2).Background(p.Border)
				}
			})
		})
		ui.Row(c).FillWidth().Height(14).Gap(4).Children(func() {
			for _, tone := range []gfx.Color{p.Accent, p.Border, p.Secondary} {
				ui.Column(c).Grow(1).Height(14).Radius(3).Gradient(ui.ToRight, tone, p.Primary.Mix(tone, .62))
			}
		})
	})
}
