package app

import (
	"context"

	"github.com/vivaui/viva/ui"
)

type wallpaperInfoDialog struct {
	open   bool
	data   wallpaperInfoData
	cancel context.CancelFunc
}

func (g *gallery) closeWallpaperInfo() {
	if g.infoDialog != nil {
		g.infoDialog.cancel()
		g.infoDialog = nil
	}
}

func (g *gallery) openWallpaperInfo(item OnlineItem) {
	manager, library := g.downloads, g.library
	g.showWallpaperInfo(wallpaperInfoData{
		ID: item.ID, Title: item.Title, Resolution: resolutionLabel(item.Width, item.Height),
		Size: tr("读取中…"), Downloaded: tr("读取中…"),
	}, func(ctx context.Context) wallpaperInfoData {
		if manager == nil {
			return wallpaperInfoData{
				ID: item.ID, Title: item.Title, Resolution: resolutionLabel(item.Width, item.Height),
				Size: tr("未知"), Downloaded: tr("未知"),
			}
		}
		var paths []string
		if library != nil {
			paths = library.downloadedPaths(item)
		}
		return manager.wallpaperInfo(ctx, item, paths...)
	})
}

func (g *gallery) openLocalWallpaperInfo(p picture) {
	library := g.library
	g.showWallpaperInfo(wallpaperInfoData{
		Title: p.name, Size: tr("读取中…"), Downloaded: tr("读取中…"),
	}, func(ctx context.Context) wallpaperInfoData {
		return localWallpaperInfo(ctx, library, p)
	})
}

func (g *gallery) showWallpaperInfo(initial wallpaperInfoData, load func(context.Context) wallpaperInfoData) {
	g.closeWallpaperInfo()
	parent := g.lifetime
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	dialog := &wallpaperInfoDialog{open: true, cancel: cancel, data: initial}
	g.infoDialog = dialog
	go func() {
		data := load(ctx)
		if ctx.Err() == nil {
			g.post(func() {
				if g.infoDialog == dialog {
					dialog.data = data
				}
			})
		}
	}()
}

func (g *gallery) drawWallpaperInfo(c ui.C) {
	dialog := g.infoDialog
	if dialog == nil {
		return
	}
	ui.Modal(c, &dialog.open, tr("壁纸详情"), ui.ModalSpec{Width: min(420, c.Bounds().Width-24)}, func() {
		data := dialog.data
		for _, field := range [][2]string{
			{tr("标题"), data.Title}, {tr("分辨率"), data.Resolution}, {tr("大小"), data.Size},
			{tr("下载时间"), data.Downloaded}, {"ID", data.ID},
		} {
			ui.Row(c).FillWidth().PadY(4).Gap(8).Children(func() {
				ui.Text(c, field[0]).Width(76).Muted()
				value := field[1]
				if value == "" {
					value = tr("未知")
				}
				ui.Wrap(c, value).Grow(1)
			})
		}
	}, nil)
	if !dialog.open {
		g.closeWallpaperInfo()
	}
}
