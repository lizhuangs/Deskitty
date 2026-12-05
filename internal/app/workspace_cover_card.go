package app

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// 标题、类型和操作共用封面的边界，窗口缩放时仍然贴在图内。
func (g *gallery) coverCard(c ui.C, key string, cardID gfx.ID, title string, width float32, bitmap gfx.Bitmap, dynamic bool, feedback downloadStatus, apply, preview func()) ui.Box {
	height := width * 9 / 16
	card := ui.Column(c.Key(key)).Size(width, height).Radius(16).Clip().Background(ui.RGB(39, 46, 50)).Hit(cardID, "预览 "+title)
	applyID := gfx.Item(g.cardIndex("apply:"+key) + 1)
	hover := c.Canvas().Hovered()
	white := ui.RGB(255, 255, 255)
	glass := gfx.RGBA(18, 26, 29, 0.72)
	card.Children(func() {
		if bitmap.Pix != nil {
			wallpaperCover(c, bitmap, width, height)
		}
		if dynamic || preview != nil {
			ui.Row(c).Absolute().Right(6).Top(5).Gap(4).Items(ui.Center).Children(func() {
				if dynamic {
					ui.Text(c, "动态").Color(white).FontSize(12).PadX(7).PadY(2).Radius(12).Background(glass)
				}
				if preview != nil && g.coverPreviewButton(c, key, width < 135, 24).Clicked() {
					preview()
				}
			})
		}
		titleWidth := width - 20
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
		pointerOnCard := hover == cardID || hover == applyID || (preview != nil && hover == gfx.Item(g.cardIndex("preview:"+key)+1))
		if pointerOnCard && !(feedback.busy && feedback.token != 0) {
			buttonWidth := min(float32(88), width-16)
			titleWidth -= buttonWidth + 6
			buttonHeight, bottom := float32(29), float32(8)
			if compactFeedback {
				buttonHeight, bottom = 24, 3
			}
			button := ui.Button(c, "设为壁纸").Hit(applyID, "设为壁纸").Absolute().Right(8).Bottom(bottom).Width(buttonWidth).Height(buttonHeight).Pad(0).Radius(15).Color(white).Background(glass)
			button.Hover(ui.Look{}.Color(white).Background(gfx.RGBA(18, 26, 29, 0.84)))
			if button.Clicked() {
				apply()
			}
		}
		ui.Text(c, title).Absolute().Left(10).Bottom(9).MaxWidth(max(1, titleWidth)).Bold().Color(white).Ellipsis()
		wallpaperCorners(c, width, height, 16, c.Theme().Background)
	})
	return card
}

// Viva 的 Clip 按矩形裁切子元素。最后绘制四个外角，让封面、视频帧和浮层共用圆角。
var wallpaperCornerIcons = func() [4]gfx.Icon {
	var icons [4]gfx.Icon
	for i := range icons {
		x, y := float32(i%2), float32(i/2)
		dx, dy := 1-2*x, 1-2*y
		const arc = 0.448 // 四分之一圆的三次贝塞尔控制点
		icons[i] = gfx.Icon{ViewBox: 1, Commands: []gfx.PathCommand{
			gfx.MoveTo(x, y), gfx.LineTo(x+dx, y),
			gfx.CubicTo(x+arc*dx, y, x, y+arc*dy, x, y+dy), gfx.ClosePath(),
		}}
	}
	return icons
}()

func wallpaperCorners(c ui.C, width, height, radius float32, background gfx.Color) {
	radius = min(radius, width/2, height/2)
	for i, icon := range wallpaperCornerIcons {
		ui.Icon(c, icon).Absolute().Size(radius, radius).Color(background).
			Left(float32(i%2)*(width-radius)).Top(float32(i/2)*(height-radius))
	}
}

var cardPreviewIcon = gfx.Icon{
	ViewBox: 24, Stroke: 1.8, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(2, 12), gfx.CubicTo(7, 3, 17, 3, 22, 12), gfx.CubicTo(17, 21, 7, 21, 2, 12), gfx.ClosePath(),
		gfx.MoveTo(15, 12), gfx.CubicTo(15, 16, 9, 16, 9, 12), gfx.CubicTo(9, 8, 15, 8, 15, 12), gfx.ClosePath(),
	},
}

func (g *gallery) coverPreviewButton(c ui.C, key string, compact bool, height float32) ui.Box {
	id := gfx.Item(g.cardIndex("preview:"+key) + 1)
	button := ui.Button(c, desktopPreviewLabel).Hit(id, desktopPreviewLabel).Icon(cardPreviewIcon).Pad(0).Height(height).Radius(height / 2).FontSize(12).Color(ui.RGB(255, 255, 255)).Background(gfx.RGBA(18, 26, 29, .76)).Tooltip(desktopPreviewLabel)
	if compact {
		return button.IconOnly().Width(30)
	}
	return button.Width(86)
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
		ui.Progress(c, float32(state.done)/float32(state.total)).Label("壁纸下载进度").FillWidth()
	} else {
		ui.Progress(c, 0).Label("壁纸处理进度").FillWidth().Indeterminate()
	}
}
