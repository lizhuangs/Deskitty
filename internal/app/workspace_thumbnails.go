package app

import (
	"context"
	"slices"

	"github.com/vivaui/viva/gfx"
)

// 只统计解码后的像素缓冲区。当前布局优先，避免超过预算时反复淘汰屏内图片。
const (
	thumbnailBudget  = 128 << 20
	maxThumbnailEdge = 640
)

func thumbnailLimit(pixels float32) int {
	for _, limit := range [...]int{192, 320, 480} {
		if pixels <= float32(limit) {
			return limit
		}
	}
	return maxThumbnailEdge
}

// 档位表示 16:9 卡片的宽度，解码器限制的是原图长边。
// 向上取整以覆盖裁切区域，保留完整画幅供预览使用。
func coverEdge(width, height, target int) int {
	longest := int64(max(width, height))
	required := func(pixels, source int) int64 {
		return (int64(pixels)*longest + int64(source) - 1) / int64(source)
	}
	return int(min(maxThumbnailEdge, max(required(target, width), required(target*9/16, height))))
}

func loadCoverThumbnail(path string, target int) (gfx.Bitmap, error) {
	source, err := decodeImage(path)
	if err != nil {
		return gfx.Bitmap{}, err
	}
	size := source.Bounds().Size()
	return bitmapFromImage(source, coverEdge(size.X, size.Y, target)), nil
}

func loadVideoCover(ctx context.Context, path string, target int, decode func(string, int) (gfx.Bitmap, error)) (gfx.Bitmap, error) {
	frame, err := decode(path, target)
	if err != nil || ctx.Err() != nil || min(frame.Width, frame.Height) <= 0 || max(frame.Width, frame.Height) < target {
		return frame, err
	}
	// 本地视频需先取得首帧才能判断比例，补取失败时继续使用首帧。
	edge := coverEdge(frame.Width, frame.Height, target)
	if edge > target {
		if larger, err := decode(path, edge); err == nil {
			return larger, nil
		}
	}
	return frame, nil
}

func (g *gallery) resizingCards() bool {
	return g.displayOpen && (g.gridSlider.Dragging() || g.cardSize.Dragging())
}

type thumbnailTask struct {
	key    string
	cancel context.CancelFunc
}

func (g *gallery) startThumbnails() {
	g.thumbnails = make(map[string]gfx.Bitmap)
	g.thumbBytes, g.thumbOrder = 0, nil
	g.thumbLimits = make(map[string]int)
	g.thumbPending = make(map[string]thumbnailTask)
	g.thumbFailed = make(map[string]bool)
	g.thumbKeys = make(map[string]string)
	g.thumbVisible = make(map[string]bool)
	g.thumbRequests = make(map[string]int)
	g.thumbContext, g.thumbCancel = context.WithCancel(g.lifetime)
}

func (g *gallery) loadThumbnail(ctx context.Context, job thumbnailJob) {
	path := job.path
	var err error
	if job.item != nil {
		path, err = job.manager.Fetch(ctx, *job.item, "cover", nil)
	}
	var bitmap gfx.Bitmap
	if err == nil && ctx.Err() == nil {
		if job.video {
			bitmap, err = loadVideoCover(ctx, path, job.limit, videoThumbnail)
		} else {
			bitmap, err = loadCoverThumbnail(path, job.limit)
		}
	}
	g.post(func() {
		task := g.thumbPending[job.path]
		delete(g.thumbPending, job.path)
		defer task.cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			g.thumbFailed[job.key] = true
			return
		}
		// 仅在成功后同时更新版本、清晰度和像素。
		g.thumbKeys[job.path] = job.key
		g.thumbLimits[job.path] = job.limit
		g.cacheThumbnail(job.path, bitmap)
	})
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
		if _, busy := g.thumbPending[old]; (excess <= 0 && g.thumbBytes <= budget) || g.thumbVisible[old] || busy {
			return false
		}
		g.dropThumbnail(old)
		excess--
		return true
	})
}

func (g *gallery) scheduleThumbnail(job thumbnailJob) {
	if g.thumbContext == nil || g.stopped || (g.deleting && job.path == g.deletionTarget.path) {
		return
	}
	g.thumbVisible[job.path] = true
	if key := g.thumbKeys[job.path]; key != "" && key != job.key {
		g.removeThumbnail(job.path)
	}
	if g.thumbFailed[job.key] || (g.thumbnails[job.path].Pix != nil && (g.thumbLimits[job.path] >= job.limit || g.resizingCards())) {
		return
	}
	// 同一素材可能同时出现在轮播、榜单和网格，取本帧需要的最高档位。
	if i, ok := g.thumbRequests[job.path]; ok {
		if job.limit > g.thumbJobs[i].limit {
			g.thumbJobs[i] = job
		}
		return
	}
	g.thumbRequests[job.path] = len(g.thumbJobs)
	g.thumbJobs = append(g.thumbJobs, job)
}

func (g *gallery) dispatchThumbnails() {
	if g.thumbContext == nil || g.thumbContext.Err() != nil {
		return
	}
	// 只使用本帧的需求；拖动期间保留的旧缓存不占用下载名额。
	for path, task := range g.thumbPending {
		if i, ok := g.thumbRequests[path]; !ok || g.thumbJobs[i].key != task.key {
			task.cancel()
		}
	}
	// 最多同时执行四个任务，空白卡片优先于清晰度升级。
	for _, upgrade := range []bool{false, true} {
		for _, job := range g.thumbJobs {
			if len(g.thumbPending) >= 4 {
				break
			}
			if _, busy := g.thumbPending[job.path]; busy || (g.thumbnails[job.path].Pix != nil) != upgrade {
				continue
			}
			ctx, cancel := context.WithCancel(g.thumbContext)
			g.thumbPending[job.path] = thumbnailTask{key: job.key, cancel: cancel}
			job.manager = g.downloads
			go g.loadThumbnail(ctx, job)
		}
	}
	clear(g.thumbRequests)
	clear(g.thumbJobs)
	g.thumbJobs = g.thumbJobs[:0]
}
