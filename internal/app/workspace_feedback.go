package app

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func workspaceEmpty(c ui.C, icon gfx.Icon, message string) {
	p := c.Theme()
	ui.Column(c).Fill().Center().Gap(12).Children(func() {
		ui.Column(c).Size(56, 56).Radius(28).Background(p.Background.Mix(workspaceAccent(p), .1)).Center().Children(func() {
			ui.Icon(c, icon).Size(26, 26).Color(workspaceAccent(p))
		})
		ui.Wrap(c, message).Muted()
	})
}

func feedStatus(c ui.C, message string, loading bool) {
	ui.Row(c).FillWidth().Center().Gap(8).Children(func() {
		if loading {
			ui.Progress(c, 0).Width(48).Label(message).Indeterminate()
		}
		ui.Text(c, message).FontSize(12).Muted()
	})
}

func coverSkeleton(c ui.C, width, height float32) {
	p := c.Theme()
	ui.Column(c).Size(width, height).Radius(12).Gradient(ui.ToBottomRight, p.Muted, p.Muted.Mix(p.Foreground, .08)).Center().Children(func() {
		ui.Icon(c, imageTabIcon).Size(24, 24).Color(p.Muted.Mix(p.Foreground, .24))
	})
}

// 首屏尚无素材时不创建列表，避免占位项参与分页、曝光和滚动定位。
func (g *gallery) loadingRow(c ui.C) {
	columns, width := g.gridDimensions(c)
	ui.Row(c).FillWidth().Gap(gridGap).Clip().Children(func() {
		for range columns {
			coverSkeleton(c, width, width*9/16)
		}
	})
}

func thumbnailCover(c ui.C, id gfx.ID, bitmap gfx.Bitmap, width, height, zoom float32) {
	var target float32
	if bitmap.Pix != nil {
		target = 1
	}
	opacity := c.Canvas().Animate(id, 2, target, gfx.DefaultMotion())
	if bitmap.Pix == nil {
		coverSkeleton(c, width, height)
		return
	}
	ui.Column(c).Size(width, height).Opacity(opacity).Children(func() {
		wallpaperCoverZoom(c, bitmap, width, height, zoom)
	})
}

// 只解除当前素材的失败标记，交给现有队列去重和调度。
func (g *gallery) thumbnailRetry(c ui.C, instance, key string, width, height float32) {
	if !g.thumbFailed[key] {
		return
	}
	id := gfx.Item(g.cardIndex("retry:"+instance) + 1)
	if ui.Button(c.Key(instance), tr("重试")).Hit(id, tr("重试")).Absolute().Left((width-56)/2).Top((height-24)/2).
		Size(56, 24).Pad(0).FontSize(12).Radius(12).Clicked() {
		delete(g.thumbFailed, key)
		c.Canvas().RequestFrame()
	}
}
