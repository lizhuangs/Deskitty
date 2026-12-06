package app

import (
	"math"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// Viva 的位图按整数逻辑像素提交给平台。父布局仍然占用原始分数宽度，
// 仅将绘图区域的两端对齐；视频、封面、背景和角上的浮层由此共用同一边界。
type wallpaperPixelLayout struct{}

func (wallpaperPixelLayout) MeasureWidth(*ui.LayoutContext) float32  { return 0 }
func (wallpaperPixelLayout) MeasureHeight(*ui.LayoutContext) float32 { return 0 }

func pixelEdge(edge float32) float32 { return float32(math.Floor(float64(edge) + .5)) }

func (wallpaperPixelLayout) PlaceWidth(ctx *ui.LayoutContext, bounds ui.Rect) {
	x := pixelEdge(bounds.X)
	ctx.SetX(0, x)
	ctx.SetWidth(0, pixelEdge(bounds.X+bounds.Width)-x)
}
func (wallpaperPixelLayout) PlaceHeight(ctx *ui.LayoutContext, bounds ui.Rect) {
	y := pixelEdge(bounds.Y)
	ctx.SetY(0, y)
	ctx.SetHeight(0, pixelEdge(bounds.Y+bounds.Height)-y)
}

func wallpaperPanel(c ui.C, width, height, radius float32, background gfx.Color) ui.Box {
	var panel ui.Box
	ui.CustomLayout(c, wallpaperPixelLayout{}).Size(width, height).Children(func() {
		panel = ui.Column(c).Clip().DrawOver(func(d *ui.DrawContext) {
			r := d.Rect
			// 内边缘就是图片的圆角；外边缘和直边位于图片裁切区以外。
			scale := d.Canvas.PixelScale()
			left, top := pixelEdge(r.X*scale)/scale, pixelEdge(r.Y*scale)/scale
			right, bottom := pixelEdge((r.X+r.Width)*scale)/scale, pixelEdge((r.Y+r.Height)*scale)/scale
			border := float32(math.Ceil(float64(radius*scale))) / scale
			d.Canvas.RoundedOutline(gfx.Rect{X: left - border, Y: top - border, Width: right - left + 2*border, Height: bottom - top + 2*border}, radius+border, border, d.Fade(background))
		})
	})
	return panel
}
