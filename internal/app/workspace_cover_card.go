package app

import (
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// 底部保留一段纯色遮罩，让文字和圆角边缘有稳定的对比度。
func coverShade(c ui.C, height float32) {
	dark := gfx.RGBA(7, 14, 26, .72)
	ui.Column(c).Absolute().Bottom(0).Left(0).FillWidth().Height(height).Children(func() {
		ui.Column(c).FillWidth().Grow(1).Gradient(ui.ToBottom, gfx.RGBA(7, 14, 26, 0), dark)
		ui.Column(c).FillWidth().Height(8).Background(dark)
	})
}

func coverActive(c ui.C, ids ...gfx.ID) bool {
	for _, id := range ids {
		if id == c.Canvas().Hovered() || id == c.Canvas().Focused() {
			return true
		}
	}
	return false
}

// 标题、类型和操作共用封面的边界，窗口缩放时仍然贴在图内。
func (g *gallery) coverCard(c ui.C, key string, cardID gfx.ID, title string, width float32, bitmap gfx.Bitmap, dynamic bool, feedback downloadStatus, apply, preview func(), tags ...wallpaperTag) ui.Box {
	height := width * 9 / 16
	card := wallpaperPanel(c.Key(key), width, height, 16, c.Theme().Background).Background(ui.RGB(39, 46, 50)).Hit(cardID, tr("预览 ")+title)
	applyID := gfx.Item(g.cardIndex("apply:"+key) + 1)
	hero := strings.HasPrefix(key, "home-hero:")
	active := coverActive(c, cardID, applyID, gfx.Item(g.cardIndex("preview:"+key)+1))
	var target float32
	if active {
		target = 1
	}
	progress := c.Canvas().Animate(cardID, 1, target, gfx.DefaultMotion())
	inset, shade := float32(12), float32(76)
	if hero {
		inset, shade = 20, 148
	}
	white := ui.RGB(255, 255, 255)
	glass := gfx.RGBA(18, 26, 29, 0.72)
	card.Children(func() {
		if bitmap.Pix != nil {
			wallpaperCoverZoom(c, bitmap, width, height, 1+.03*progress)
		}
		coverShade(c, min(height, shade))
		if dynamic {
			ui.Text(c, tr("动态")).Absolute().Left(9).Top(8).Color(white).FontSize(12).PadX(7).PadY(2).Radius(12).Background(glass)
		}
		if preview != nil && g.coverPreviewButton(c, key, width-64, 24).Absolute().Right(9).Top(8).Opacity(progress).Clicked() {
			preview()
		}
		titleWidth := width - 2*inset
		slideCount := 0
		if hero {
			slideCount = len(g.feeds[g.tab].carouselItems())
		}
		if slideCount > 1 {
			titleWidth -= float32(slideCount*14 + 24)
		}
		tagWidth := titleWidth
		compactFeedback := feedback.message != "" && height < 100
		if feedback.message != "" {
			panelWidth, panelHeight := min(float32(140), max(1, width-18)), float32(26)
			gap := float32(3)
			if feedback.busy {
				panelHeight = 40
			}
			if compactFeedback {
				panelHeight, gap = 21, 0
			}
			ui.Column(c).Absolute().Left((width-panelWidth)/2).Top((height-panelHeight)/2).Size(panelWidth, panelHeight).PadX(10).Gap(gap).Center().Radius(10).Background(glass).Children(func() {
				ui.Text(c, feedback.message).FontSize(13).Color(white).Ellipsis()
				wallpaperProgress(c, feedback)
			})
		}
		if apply != nil && active && !(feedback.busy && feedback.token != 0) {
			buttonHeight, bottom := float32(29), float32(8)
			if compactFeedback {
				buttonHeight, bottom = 24, 3
			}
			if slideCount > 1 || hero && len(tags) > 0 {
				bottom = 48
			}
			button, buttonWidth := coverApplyButton(c, applyID, width-40, buttonHeight)
			button.Absolute().Right(inset).Bottom(bottom).Background(glass)
			titleWidth -= buttonWidth + 6
			button.Hover(ui.Look{}.Color(white).Background(gfx.RGBA(18, 26, 29, 0.84)))
			if button.Clicked() {
				apply()
			}
		}
		bottom, font := float32(10), float32(14)
		if hero {
			font = 26
			bottom = 18
			if len(tags) > 0 {
				bottom = 48
				ui.Row(c).Absolute().Left(inset).Bottom(16).Gap(6).Children(func() {
					remaining := tagWidth
					for _, tag := range tags[:min(len(tags), 5)] {
						if tag.ID <= 0 || tag.Name == "" {
							continue
						}
						w := min(float32(120), float32(len([]rune(tag.Name))*14+18))
						if remaining < w {
							break
						}
						remaining -= w + 6
						if ui.Button(c, tag.Name).Width(w).Height(24).Pad(0).Radius(12).FontSize(12).Background(gfx.RGBA(255, 255, 255, .20)).Color(white).Clicked() {
							g.openResults(&searchResults{tagID: tag.ID, query: tag.Name, kind: g.tab})
						}
					}
				})
			}
		}
		ui.Text(c, title).Absolute().Left(inset).Bottom(bottom).FontSize(font).MaxWidth(max(1, titleWidth)).Bold().Color(white).Ellipsis()
	})
	return card
}

var cardPreviewIcon = gfx.Icon{
	ViewBox: 24, Stroke: 1.8, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(2, 12), gfx.CubicTo(7, 3, 17, 3, 22, 12), gfx.CubicTo(17, 21, 7, 21, 2, 12), gfx.ClosePath(),
		gfx.MoveTo(15, 12), gfx.CubicTo(15, 16, 9, 16, 9, 12), gfx.CubicTo(9, 8, 15, 8, 15, 12), gfx.ClosePath(),
	},
}

func (g *gallery) coverPreviewButton(c ui.C, key string, available, height float32) ui.Box {
	id := gfx.Item(g.cardIndex("preview:"+key) + 1)
	label := tr(desktopPreviewLabel)
	button := ui.Button(c, label).Hit(id, label).Icon(cardPreviewIcon).Pad(0).Height(height).Radius(height / 2).FontSize(12).Color(ui.RGB(255, 255, 255)).Background(gfx.RGBA(18, 26, 29, .76))
	// 为预览图标、图文间距及两侧内边距留出空间。
	width := c.Canvas().TextWidthWeight(label, 12, 500) + 38
	if width > available {
		return button.IconOnly().Width(30).Tooltip(label)
	}
	return button.Width(width)
}

func coverApplyButton(c ui.C, id gfx.ID, available, height float32) (ui.Box, float32) {
	label := tr("设为壁纸")
	button := ui.Button(c, label).Hit(id, label).Height(height).Pad(0).Radius(height / 2).FontSize(13).Color(ui.RGB(255, 255, 255)).Background(gfx.RGBA(18, 26, 29, .76))
	width := c.Canvas().TextWidthWeight(label, 13, 500) + 16
	if width > available {
		return button.Icon(imageTabIcon).IconOnly().Width(30).Tooltip(label), 30
	}
	return button.Width(width), width
}

func (g *gallery) wallpaperFeedback(c ui.C, source string) {
	if state := g.wallpaperState(source); state.message != "" {
		ui.Text(c, state.message)
		wallpaperProgress(c, state)
	}
}

func wallpaperProgress(c ui.C, state downloadStatus) {
	if !state.busy {
		return
	}
	if state.fetching && state.total > 0 {
		ui.Progress(c, float32(state.done)/float32(state.total)).Label(tr("壁纸下载进度")).FillWidth()
	} else {
		ui.Progress(c, 0).Label(tr("壁纸处理进度")).FillWidth().Indeterminate()
	}
}
