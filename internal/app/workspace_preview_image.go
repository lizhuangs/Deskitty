package app

import (
	"context"

	"github.com/vivaui/viva/gfx"
)

func (g *gallery) openOnlineImagePreview(ctx context.Context, cancel context.CancelFunc, token uint64, item OnlineItem, manager *DownloadManager) {
	seed := g.thumbnails["online:"+item.ID]
	g.application.Post(func() {
		if g.stopped || token != g.previewIntent {
			return
		}
		if g.preview != nil {
			g.preview.Close()
		}
		g.previewPath = ""
		window, err := openProgressiveImagePreviewWithFooter(g.application, item.Title+tr(" — 图片预览"), seed, g.previewFooter(item), func(windowCtx context.Context) (gfx.Bitmap, error) {
			stop := context.AfterFunc(windowCtx, cancel)
			defer stop()
			path := manager.FullPath(item)
			var err error
			if path == "" {
				path, err = manager.Fetch(ctx, item, "preview", nil)
			}
			if err != nil {
				return gfx.Bitmap{}, err
			}
			if err = ctx.Err(); err != nil {
				return gfx.Bitmap{}, err
			}
			release := manager.Pin(path)
			defer release()
			g.post(func() {
				if token == g.previewIntent && ctx.Err() == nil {
					g.previewPath = path
				}
			})
			return loadBitmap(path, 3840)
		}, cancel)
		if err != nil {
			g.status = err.Error()
			cancel()
			return
		}
		g.preview = window
	})
}
