package app

import (
	"context"
	"path/filepath"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type imagePreview struct {
	footer func(ui.C)
	bitmap gfx.Bitmap
	status string
}

func (p *imagePreview) view(c ui.C) {
	bounds := c.Bounds()
	ui.Column(c).Fill().Background(ui.RGB(20, 22, 25)).Children(func() {
		height := bounds.Height - 64
		if p.footer != nil {
			height -= 52
		}
		ui.Column(c).Grow(1).FillWidth().Clip().Center().Pad(16).Gap(8).Children(func() {
			if p.bitmap.Pix != nil {
				showImage(c, p.bitmap, max(1, bounds.Width-32), max(1, height))
			}
			if p.status != "" {
				ui.Wrap(c, p.status).Color(ui.RGB(224, 226, 231))
			}
		})
		if p.footer != nil {
			p.footer(c)
		}
	})
}

func openImagePreview(application *app.Application, path string, onClose ...func()) (*app.Window, error) {
	return openImagePreviewSeed(application, path, gfx.Bitmap{}, nil, onClose...)
}

func openImagePreviewSeed(application *app.Application, path string, seed gfx.Bitmap, footer func(ui.C), onClose ...func()) (*app.Window, error) {
	return openProgressiveImagePreviewWithFooter(application, filepath.Base(path)+tr(" — 图片预览"), seed, footer, func(ctx context.Context) (gfx.Bitmap, error) {
		if err := ctx.Err(); err != nil {
			return gfx.Bitmap{}, err
		}
		return loadBitmap(path, 3840)
	}, onClose...)
}

func openProgressiveImagePreview(application *app.Application, title string, seed gfx.Bitmap, load func(context.Context) (gfx.Bitmap, error), onClose ...func()) (*app.Window, error) {
	return openProgressiveImagePreviewWithFooter(application, title, seed, nil, load, onClose...)
}

func openProgressiveImagePreviewWithFooter(application *app.Application, title string, seed gfx.Bitmap, footer func(ui.C), load func(context.Context) (gfx.Bitmap, error), onClose ...func()) (*app.Window, error) {
	ctx, cancel := context.WithCancel(context.Background())
	task := newPreviewTask(onClose)
	model := &imagePreview{bitmap: seed, status: tr("正在加载图片…"), footer: footer}
	if seed.Pix != nil {
		model.status = tr("正在加载高清图…")
	}
	var wake app.Invalidator
	var window *app.Window
	var err error
	window, err = ui.OpenWindow(application, app.Config{
		Title: title, Width: 1180, Height: 780, MinWidth: 360, MinHeight: 280, Invalidator: &wake,
		OnClosed: func() { cancel(); task.close() },
	}, ui.PageConfig{View: func(c ui.C) {
		if ui.Shortcut(c, 0, "escape") && window != nil {
			application.Post(window.Close)
		}
		model.view(c)
	}})
	if err != nil {
		cancel()
		return nil, err
	}
	registerPreviewTask(window, task)
	go func() {
		defer cancel()
		bitmap, err := load(ctx)
		if !task.loaded(nil) {
			return
		}
		wake.Post(func() {
			if task.isClosed() {
				return
			}
			if err != nil {
				model.status = tr("高清图加载失败，已保留当前预览。")
				if model.bitmap.Pix == nil {
					model.status = tr("无法加载图片：") + err.Error()
				}
				return
			}
			model.bitmap, model.status = bitmap, ""
		})
	}()
	return window, nil
}
