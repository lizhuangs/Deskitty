package app

import (
	"context"
	"slices"

	"github.com/vivaui/viva/gfx"
)

func (g *gallery) startThumbnails() {
	g.thumbnails = make(map[string]gfx.Bitmap)
	g.thumbPending = make(map[string]bool)
	g.thumbBusy = make(map[string]int)
	g.thumbFailed = make(map[string]bool)
	g.thumbKeys = make(map[string]string)
	g.thumbVisible = make(map[string]bool)
	g.thumbJobs = make(chan thumbnailJob, 128)
	ctx, cancel := context.WithCancel(g.lifetime)
	g.thumbCancel = cancel
	for range 4 {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case job := <-g.thumbJobs:
					path := job.path
					var err error
					if job.item != nil {
						path, err = job.manager.Fetch(ctx, *job.item, "cover", nil)
					}
					var bitmap gfx.Bitmap
					if err == nil {
						if job.video {
							bitmap, err = videoThumbnail(path, 640)
						} else {
							bitmap, err = loadBitmap(path, 640)
						}
					}
					g.post(func() {
						g.thumbBusy[job.path]--
						delete(g.thumbPending, job.key)
						if g.thumbKeys[job.path] != job.key {
							return
						}
						if err != nil {
							g.thumbFailed[job.key] = true
							return
						}
						g.cacheThumbnail(job.path, bitmap)
					})
				}
			}
		}()
	}
}

func (g *gallery) cacheThumbnail(path string, bitmap gfx.Bitmap) {
	g.thumbnails[path] = bitmap
	// 同一路径更新或重新导入时只保留最新记录。
	if i := slices.Index(g.thumbOrder, path); i >= 0 {
		g.thumbOrder = slices.Delete(g.thumbOrder, i, i+1)
	}
	g.thumbOrder = append(g.thumbOrder, path)
	// 小卡片在高分屏上可能一屏超过 96 张。只淘汰离开当前布局的图片，
	// 留一部分余量供反向拖动复用，缩放本身不清空缓存。
	excess := len(g.thumbOrder) - max(96, len(g.thumbVisible)+16)
	if excess <= 0 {
		return
	}
	g.thumbOrder = slices.DeleteFunc(g.thumbOrder, func(old string) bool {
		if excess == 0 || g.thumbVisible[old] || g.thumbPending[g.thumbKeys[old]] {
			return false
		}
		delete(g.thumbnails, old)
		delete(g.thumbKeys, old)
		excess--
		return true
	})
}

func (g *gallery) enqueueThumbnail(job thumbnailJob) {
	if g.thumbJobs == nil || g.stopped || (g.deleting && job.path == g.deleteTarget.path) || g.thumbFailed[job.key] {
		return
	}
	if g.thumbKeys[job.path] == job.key && (g.thumbPending[job.key] || g.thumbnails[job.path].Pix != nil) {
		return
	}
	job.manager = g.downloads
	select {
	case g.thumbJobs <- job:
		g.thumbBusy[job.path]++
		g.thumbPending[job.key] = true
		g.thumbKeys[job.path] = job.key
	default:
	}
}

func (g *gallery) scheduleThumbnail(job thumbnailJob) {
	if g.thumbJobs == nil || g.stopped || g.thumbFailed[job.key] || (g.deleting && job.path == g.deletionTarget.path) {
		return
	}
	g.thumbVisible[job.path] = true
	if g.thumbKeys[job.path] == job.key && (g.thumbPending[job.key] || g.thumbnails[job.path].Pix != nil) {
		return
	}
	g.post(func() { g.enqueueThumbnail(job) })
}
