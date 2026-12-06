package app

import (
	"context"
	"runtime"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui/video"
)

func (p *discoveryDetail) close() {
	if p == nil {
		return
	}
	if p.cancel != nil {
		p.cancel()
	}
	if p.playTask != nil {
		p.playTask.close()
		p.playTask = nil
	}
	p.player = nil
	p.image = gfx.Bitmap{}
}

func (g *gallery) startDetailVideo(ctx context.Context, page *discoveryDetail) {
	if page.item.Type != 1 || g.downloads == nil || g.application == nil {
		return
	}
	manager, item := g.downloads, page.item
	task := newPreviewTask(nil)
	if runtime.GOOS == "windows" {
		task.uiPost = g.application.Post
	}
	page.playTask = task
	go func() {
		path := manager.FullPath(item)
		var err error
		if path == "" {
			path, err = manager.Fetch(ctx, item, "preview", nil)
		}
		if err != nil || ctx.Err() != nil {
			task.loaded(nil)
			if err != nil && ctx.Err() == nil {
				g.post(func() {
					if page == g.detailPage {
						page.videoError = err.Error()
					}
				})
			}
			return
		}
		load := func() {
			if ctx.Err() != nil {
				task.loaded(nil)
				return
			}
			release := manager.Pin(path)
			player, closePlayer, openErr := openVideoPlayer(path)
			if !task.loaded(func() {
				if closePlayer != nil {
					closePlayer()
				}
				release()
			}) {
				return
			}
			g.post(func() {
				if page != g.detailPage || ctx.Err() != nil {
					return
				}
				if openErr != nil {
					page.videoError = openErr.Error()
					return
				}
				page.player = player
				player.Fit(video.Contain)
				player.SetMuted(true)
				player.SetLoop(true)
				player.Play()
			})
		}
		if task.uiPost != nil {
			task.uiPost(load)
		} else {
			load()
		}
	}()
}
