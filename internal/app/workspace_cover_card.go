package app

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// 标题、类型和操作共用封面的边界，窗口缩放时仍然贴在图内。
func (g *gallery) coverCard(c ui.C, key string, cardID gfx.ID, title string, width float32, bitmap gfx.Bitmap, dynamic bool, apply func()) ui.Box {
	height := width * 9 / 16
	card := ui.Column(c.Key(key)).Size(width, height).Radius(12).Clip().Background(ui.RGB(39, 46, 50)).Hit(cardID, "预览 "+title)
	applyID := gfx.Item(g.cardIndex("apply:"+key) + 1)
	hover := c.Canvas().Hovered()
	white := ui.RGB(255, 255, 255)
	glass := gfx.RGBA(18, 26, 29, 0.72)
	card.Children(func() {
		if bitmap.Pix != nil {
			wallpaperCover(c, bitmap, width, height)
		}
		if dynamic {
			ui.Row(c).Absolute().Right(8).Top(8).Radius(12).PadX(8).PadY(2).Background(glass).Children(func() {
				ui.Text(c, "动态").Color(white).FontSize(12)
			})
		}
		titleWidth := width - 20
		if hover == cardID || hover == applyID {
			buttonWidth := min(float32(88), width-16)
			titleWidth -= buttonWidth + 6
			button := ui.Button(c, "设为壁纸").Hit(applyID, "设为壁纸").Absolute().Right(8).Bottom(8).Width(buttonWidth).Height(29).Pad(0).Radius(15).Color(white).Background(glass)
			button.Hover(ui.Look{}.Color(white).Background(gfx.RGBA(18, 26, 29, 0.84)))
			if button.Clicked() {
				apply()
			}
		}
		ui.Text(c, title).Absolute().Left(10).Bottom(9).MaxWidth(max(1, titleWidth)).Bold().Color(white).Ellipsis()
	})
	return card
}
