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
	g.closeWallpaperInfo()
	ctx, cancel := context.WithCancel(g.lifetime)
	dialog := &wallpaperInfoDialog{open: true, cancel: cancel, data: wallpaperInfoData{
		ID: item.ID, Title: item.Title, Resolution: resolutionLabel(item.Width, item.Height),
		Size: "读取中…", Downloaded: "读取中…",
	}}
	g.infoDialog = dialog
	manager := g.downloads
	if manager == nil {
		dialog.data.Size, dialog.data.Downloaded = "未知", "未知"
		return
	}
	library := g.library
	go func() {
		var paths []string
		if library != nil {
			paths = library.downloadedPaths(item)
		}
		data := manager.wallpaperInfo(ctx, item, paths...)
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
	ui.Modal(c, &dialog.open, "壁纸详情", ui.ModalSpec{Width: min(420, c.Bounds().Width-24)}, func() {
		data := dialog.data
		for _, field := range [][2]string{
			{"标题", data.Title}, {"分辨率", data.Resolution}, {"大小", data.Size},
			{"下载时间", data.Downloaded}, {"ID", data.ID},
		} {
			ui.Row(c).FillWidth().PadY(4).Gap(8).Children(func() {
				ui.Text(c, field[0]).Width(76).Muted()
				value := field[1]
				if value == "" {
					value = "未知"
				}
				ui.Wrap(c, value).Grow(1)
			})
		}
	}, nil)
	if !dialog.open {
		g.closeWallpaperInfo()
	}
}
