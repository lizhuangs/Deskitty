package main

import (
	"context"
	"github.com/vivaui/viva/gfx"
)

func (g *gallery) startThumbnails() {
	g.thumbnails = make(map[string]gfx.Bitmap)
	g.thumbPending = make(map[string]bool)
	g.thumbBusy = make(map[string]int)
	g.thumbFailed = make(map[string]bool)
	g.thumbKeys = make(map[string]string)
	g.mediaLabels = make(map[string]string)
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
					var resolution string
					if job.item == nil {
						resolution = localMediaResolution(path, job.video)
					}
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
						g.mediaLabels[job.path] = resolution
						if err != nil {
							g.thumbFailed[job.key] = true
						} else {
							g.thumbnails[job.path] = bitmap
						}
						g.thumbOrder = append(g.thumbOrder, job.path)
						for len(g.thumbOrder) > 96 {
							old := g.thumbOrder[0]
							g.thumbOrder = g.thumbOrder[1:]
							if old != job.path {
								delete(g.thumbnails, old)
								delete(g.thumbKeys, old)
								delete(g.mediaLabels, old)
							}
						}
					})
					if job.item != nil {
						size := job.manager.client.downloadSize(ctx, *job.item)
						if size > 0 {
							g.post(func() {
								if g.thumbKeys[job.path] == job.key {
									g.mediaLabels[job.path] = mediaSizeLabel(size)
								}
							})
						}
					}
				}
			}
		}()
	}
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
		delete(g.mediaLabels, job.path)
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
	if g.thumbKeys[job.path] == job.key && (g.thumbPending[job.key] || g.thumbnails[job.path].Pix != nil) {
		return
	}
	g.post(func() { g.enqueueThumbnail(job) })
}
