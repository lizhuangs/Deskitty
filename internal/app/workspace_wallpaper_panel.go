package app

import (
	"math"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// Viva 的位图按整数逻辑像素提交给平台。父布局仍然占用原始分数宽度，
// 仅将绘图区域的两端对齐；视频、封面、背景和角上的浮层由此共用同一边界。
type wallpaperPixelLayout struct{ scale float32 }

func (wallpaperPixelLayout) MeasureWidth(*ui.LayoutContext) float32  { return 0 }
func (wallpaperPixelLayout) MeasureHeight(*ui.LayoutContext) float32 { return 0 }

func pixelEdge(edge float32) float32 { return float32(math.Floor(float64(edge) + .5)) }

// 半个设备像素恰好经过采样中心。Metal 对位图和纯色矩形在此处的覆盖规则不同。
// 选择相邻的整数逻辑坐标，让图片与底色共用明确的边界。
func (p wallpaperPixelLayout) edge(value, inward float32) float32 {
	edge := pixelEdge(value)
	device := float64(edge * p.scale)
	if device-math.Floor(device) == .5 {
		return edge + inward
	}
	return edge
}

func (p wallpaperPixelLayout) PlaceWidth(ctx *ui.LayoutContext, bounds ui.Rect) {
	x := p.edge(bounds.X, 1)
	ctx.SetX(0, x)
	ctx.SetWidth(0, max(0, p.edge(bounds.X+bounds.Width, -1)-x))
}
func (p wallpaperPixelLayout) PlaceHeight(ctx *ui.LayoutContext, bounds ui.Rect) {
	y := p.edge(bounds.Y, 1)
	ctx.SetY(0, y)
	ctx.SetHeight(0, max(0, p.edge(bounds.Y+bounds.Height, -1)-y))
}

func wallpaperPanel(c ui.C, width, height, radius float32, background gfx.Color) ui.Box {
	var panel ui.Box
	ui.CustomLayout(c, wallpaperPixelLayout{scale: c.Canvas().PixelScale()}).Size(width, height).Children(func() {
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
