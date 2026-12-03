package main

import (
	"fmt"
	"github.com/vivaui/viva/app"
	"time"
)

func (g *gallery) startOnlineDownload(item OnlineItem, apply bool) {
	if g.downloads == nil {
		return
	}
	token := g.intent
	if apply {
		g.intent++
		token = g.intent
	}
	if g.downloadsState == nil {
		g.downloadsState = make(map[string]downloadStatus)
	}
	g.downloadsState[item.ID] = downloadStatus{message: "排队下载", busy: true}
	manager := g.downloads
	go func() {
		last := time.Time{}
		path, err := manager.Fetch(g.lifetime, item, "full", func(done, total int64) {
			if time.Since(last) < 150*time.Millisecond {
				return
			}
			last = time.Now()
			text := fmt.Sprintf("下载 %.1f MB", float64(done)/1e6)
			if total > 0 {
				text = fmt.Sprintf("下载 %d%%", done*100/total)
			}
			g.post(func() { g.downloadsState[item.ID] = downloadStatus{message: text, busy: true} })
		})
		if err == nil && g.library != nil {
			err = g.library.RegisterFile(path)
		}
		g.post(func() {
			if err != nil {
				g.downloadsState[item.ID] = downloadStatus{message: "下载失败，可重试"}
				g.status = err.Error()
				return
			}
			g.downloadsState[item.ID] = downloadStatus{message: "已下载", path: path}
			g.syncLocal()
			if apply {
				g.requestSet(path, item.Type == 1, token)
			}
		})
	}()
}

func (g *gallery) requestSet(path string, video bool, token uint64) {
	if token != g.intent || g.stopped {
		return
	}
	if g.applying {
		if g.application != nil {
			g.application.PostAfter(100*time.Millisecond, func() { g.requestSet(path, video, token) })
		}
		return
	}
	if video {
		g.setDynamicWallpaper(path)
	} else {
		g.setWallpaper(path)
	}
}

func (g *gallery) chooseDownloadDirectory() {
	g.wake.Post(func() {
		path, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: "选择下载根目录", InitialDirectory: g.downloads.DownloadDir})
		if err != nil {
			return
		}
		if err := ValidateDownloadDirectory(g.downloads.CacheDir, path); err != nil {
			g.status = "下载目录无效：" + err.Error()
			return
		}
		g.downloads = g.downloads.WithDownloadDirectory(path)
		if g.library != nil {
			go func() {
				err := g.library.UpdatePreferences(func(s *appSettings) { s.DownloadDirectory = path })
				if err != nil {
					g.post(func() { g.status = err.Error() })
				}
			}()
		}
		g.status = "下载目录：" + path
	})
}
