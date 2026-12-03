package main

import (
	"context"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

func (g *gallery) requestOnlinePreview(item OnlineItem) {
	if g.application == nil || g.downloads == nil {
		return
	}
	g.previewIntent++
	token := g.previewIntent
	if g.previewCancel != nil {
		g.previewCancel()
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	g.previewCancel = cancel
	manager := g.downloads
	g.application.Post(func() {
		if g.stopped || token != g.previewIntent {
			return
		}
		if g.preview != nil {
			g.preview.Close()
		}
		status := "正在加载预览…"
		var wake app.Invalidator
		loading, err := ui.OpenWindow(g.application, app.Config{
			Title: item.Title + " — 预览", Width: 1180, Height: 780, Invalidator: &wake, OnClosed: cancel,
		}, ui.PageConfig{View: func(c ui.C) { ui.Column(c).Fill().Center().Children(func() { ui.Wrap(c, status) }) }})
		if err != nil {
			g.status = err.Error()
			cancel()
			return
		}
		g.preview = loading
		go func() {
			path := manager.FullPath(item)
			var err error
			if path == "" {
				path, err = manager.Fetch(ctx, item, "preview", nil)
			}
			g.post(func() {
				if token != g.previewIntent || ctx.Err() != nil || loading.Closed() {
					return
				}
				if err != nil {
					status = "预览加载失败：" + err.Error()
					wake.Invalidate()
					return
				}
				release := manager.Pin(path)
				loading.Close()
				var window *app.Window
				if item.Type == 1 {
					window, err = openVideoPreview(g.application, path, release)
				} else {
					window, err = openImagePreview(g.application, path, release)
				}
				if err != nil {
					release()
					g.status = err.Error()
					return
				}
				g.previewPath = path
				g.preview = window
			})
		}()
	})
}
