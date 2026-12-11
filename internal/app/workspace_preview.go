package app

import (
	"context"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

func (g *gallery) previewFooter(item OnlineItem) func(ui.C) {
	quality := item.quality
	return func(c ui.C) {
		ui.Column(c).FillWidth().Pad(8).Background(c.Theme().Background).Children(func() {
			g.wallpaperActionBar(c, &item)
		})
		if quality != "" && quality != item.quality {
			g.requestOnlinePreview(item)
		}
		quality = item.quality
	}
}

func (g *gallery) localPreviewFooter(p picture) func(ui.C) {
	resolution := localMediaResolution(p.path, p.isVideo)
	return func(c ui.C) {
		ui.Row(c).FillWidth().Pad(8).Gap(8).Items(ui.Center).Background(c.Theme().Background).Children(func() {
			ui.Text(c, p.name).Ellipsis().MaxWidth(max(60, c.Bounds().Width-310))
			if resolution != "" {
				ui.Text(c, resolution).Muted()
			}
			ui.Spacer(c).Grow(1)
			if desktopPreviewLabel != "预览" && ui.Button(c, tr(desktopPreviewLabel)).Clicked() {
				g.previewLocalOnDesktop(p)
			}
			if ui.Button(c, tr("设为壁纸")).Disabled(g.wallpaperBusy(p.path)).Clicked() {
				g.startLocalWallpaper(p.path, p.isVideo)
			}
		})
	}
}

func (g *gallery) requestOnlinePreview(item OnlineItem) {
	if g.application == nil || g.downloads == nil {
		return
	}
	item.qualityOptions()
	g.previewIntent++
	token := g.previewIntent
	if g.previewCancel != nil {
		g.previewCancel()
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	g.previewCancel = cancel
	manager := g.downloads
	if item.Type != 1 {
		g.openOnlineImagePreview(ctx, cancel, token, item, manager)
		return
	}
	g.application.Post(func() {
		if g.stopped || token != g.previewIntent {
			return
		}
		if g.preview != nil {
			g.preview.Close()
		}
		status := tr("正在加载预览…")
		var wake app.Invalidator
		loading, err := ui.OpenWindow(g.application, app.Config{
			Title: item.Title + tr(" — 预览"), Width: 1180, Height: 780, Invalidator: &wake, OnClosed: cancel,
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
					status = tr("预览加载失败：") + err.Error()
					wake.Invalidate()
					return
				}
				release := manager.Pin(path)
				loading.Close()
				window, err := openVideoPreviewWithFooter(g.application, path, g.previewFooter(item), release)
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
