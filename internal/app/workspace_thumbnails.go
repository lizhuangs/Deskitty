package app

import (
	"context"
	"slices"

	"github.com/vivaui/viva/gfx"
)

// 只统计解码后的像素缓冲区。当前布局优先，避免超过预算时反复淘汰屏内图片。
const thumbnailBudget = 128 << 20

func thumbnailLimit(pixels float32) int {
	for _, limit := range [...]int{192, 320, 480} {
		if pixels <= float32(limit) {
			return limit
		}
	}
	return 640
}

func (g *gallery) resizingCards() bool {
	return g.displayOpen && (g.gridSlider.Dragging() || g.cardSize.Dragging())
}

func (g *gallery) startThumbnails() {
	g.thumbnails = make(map[string]gfx.Bitmap)
	g.thumbBytes, g.thumbOrder = 0, nil
	g.thumbLimits = make(map[string]int)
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
							bitmap, err = videoThumbnail(path, job.limit)
						} else {
							bitmap, err = loadBitmap(path, job.limit)
						}
					}
					g.post(func() {
						g.thumbBusy[job.path]--
						if g.thumbBusy[job.path] == 0 {
							delete(g.thumbBusy, job.path)
						}
						delete(g.thumbPending, job.key)
						if g.thumbKeys[job.path] != job.key {
							return
						}
						if err != nil {
							g.thumbFailed[job.key] = true
							if g.thumbnails[job.path].Pix == nil {
								delete(g.thumbKeys, job.path)
							}
							return
						}
						g.thumbLimits[job.path] = job.limit
						g.cacheThumbnail(job.path, bitmap)
					})
				}
			}
		}()
	}
}

func (g *gallery) cacheThumbnail(path string, bitmap gfx.Bitmap) {
	g.thumbBytes += int64(cap(bitmap.Pix)) - int64(cap(g.thumbnails[path].Pix))
	g.thumbnails[path] = bitmap
	// 同一路径更新或重新导入时只保留最新记录。
	if i := slices.Index(g.thumbOrder, path); i >= 0 {
		g.thumbOrder = slices.Delete(g.thumbOrder, i, i+1)
	}
	g.thumbOrder = append(g.thumbOrder, path)
	g.trimThumbnails(thumbnailBudget)
}

func (g *gallery) removeThumbnail(path string) {
	if i := slices.Index(g.thumbOrder, path); i >= 0 {
		g.thumbOrder = slices.Delete(g.thumbOrder, i, i+1)
	}
	g.dropThumbnail(path)
}

func (g *gallery) dropThumbnail(path string) {
	g.thumbBytes -= int64(cap(g.thumbnails[path].Pix))
	// 清晰度升级失败时保留旧图，旧图被回收后允许重新加载小图。
	delete(g.thumbFailed, g.thumbKeys[path])
	delete(g.thumbnails, path)
	delete(g.thumbKeys, path)
	delete(g.thumbLimits, path)
}

func (g *gallery) trimThumbnails(budget int64) {
	// 小卡片在高分屏上可能一屏超过 96 张。只淘汰离开当前布局的图片，
	// 留一部分余量供反向拖动复用，缩放本身不清空缓存。
	excess := len(g.thumbOrder) - max(96, len(g.thumbVisible)+16)
	if excess <= 0 && g.thumbBytes <= budget {
		return
	}
	g.thumbOrder = slices.DeleteFunc(g.thumbOrder, func(old string) bool {
		if (excess <= 0 && g.thumbBytes <= budget) || g.thumbVisible[old] || g.thumbPending[g.thumbKeys[old]] {
			return false
		}
		g.dropThumbnail(old)
		excess--
		return true
	})
}

func (g *gallery) needsThumbnail(job thumbnailJob) bool {
	if g.thumbPending[job.key] {
		return false
	}
	if g.thumbKeys[job.path] != job.key || g.thumbnails[job.path].Pix == nil {
		return true
	}
	// 放大时继续显示已有封面，松手后仅补一次所需的清晰度。
	return g.thumbLimits[job.path] < job.limit && !g.resizingCards()
}

func (g *gallery) enqueueThumbnail(job thumbnailJob) {
	if g.thumbJobs == nil || g.stopped || (g.deleting && job.path == g.deleteTarget.path) || g.thumbFailed[job.key] {
		return
	}
	if !g.thumbVisible[job.path] || !g.needsThumbnail(job) {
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
	if g.thumbJobs == nil || g.stopped || (g.deleting && job.path == g.deletionTarget.path) {
		return
	}
	g.thumbVisible[job.path] = true
	if g.thumbFailed[job.key] || !g.needsThumbnail(job) || len(g.thumbJobs) == cap(g.thumbJobs) {
		return
	}
	g.post(func() { g.enqueueThumbnail(job) })
}
