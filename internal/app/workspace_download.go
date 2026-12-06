package app

import (
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/vivaui/viva/app"
)

type wallpaperRequest struct {
	source, path string
	video        bool
	token        uint64
}

func (g *gallery) wallpaperState(source string) downloadStatus {
	state := g.downloadsState[source]
	if !state.hideAfter.IsZero() && !time.Now().Before(state.hideAfter) {
		state.message = ""
	}
	if state.busy && state.token != 0 && state.token != g.intent {
		state.busy, state.message = false, "设置已取消"
	}
	return state
}

func (g *gallery) wallpaperBusy(source string) bool {
	state := g.wallpaperState(source)
	return state.busy && state.token != 0
}

func (g *gallery) recordWallpaperState(source string, state downloadStatus) {
	if g.downloadsState == nil {
		g.downloadsState = make(map[string]downloadStatus)
	}
	if !state.busy && state.message != "" {
		const duration = 3 * time.Second
		state.hideAfter = time.Now().Add(duration)
		time.AfterFunc(duration, func() { g.wake.Invalidate() })
	}
	g.downloadsState[source] = state
}

func (g *gallery) startOnlineDownload(item OnlineItem, apply bool) {
	state := g.downloadsState[item.ID]
	if (!apply && (state.fetching || g.wallpaperState(item.ID).busy)) || (apply && g.wallpaperBusy(item.ID)) {
		return
	}
	var token uint64
	if apply {
		g.intent++
		token = g.intent
	}
	if g.downloads == nil {
		g.recordWallpaperState(item.ID, downloadStatus{message: "下载服务不可用"})
		return
	}
	if state.fetching {
		// 将同一素材正在进行的下载升级为应用请求，沿用原任务的进度。
		state.token = token
		g.recordWallpaperState(item.ID, state)
		return
	}
	g.recordWallpaperState(item.ID, downloadStatus{message: "准备壁纸…", busy: true, fetching: true, token: token})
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
			g.post(func() {
				state := g.downloadsState[item.ID]
				if state.fetching {
					state.message = text
					state.done, state.total = done, total
					g.recordWallpaperState(item.ID, state)
				}
			})
		})
		failure := "下载失败"
		if err == nil && g.library != nil {
			err = g.library.registerOnlineFile(path, item)
			failure = "素材库登记失败"
		}
		g.post(func() {
			state := g.downloadsState[item.ID]
			state.fetching, state.busy = false, false
			state.path = path
			if err != nil {
				state.message = failure + "，可重试"
				if state.token == 0 || state.token == g.intent {
					g.status = failure + "：" + err.Error()
				} else {
					state.message = "设置已取消"
				}
				g.recordWallpaperState(item.ID, state)
				return
			}
			state.message = "已下载"
			if state.token != 0 && state.token != g.intent {
				state.message = "设置已取消"
			}
			g.recordWallpaperState(item.ID, state)
			g.syncLocal()
			if state.token != 0 && state.token == g.intent {
				g.applyWallpaperRequest(wallpaperRequest{source: item.ID, path: path, video: item.Type == 1, token: state.token})
			}
		})
	}()
}

func (g *gallery) startLocalWallpaper(path string, video bool) {
	if g.wallpaperBusy(path) {
		return
	}
	g.intent++
	g.applyWallpaperRequest(wallpaperRequest{source: path, path: path, video: video, token: g.intent})
}

func (g *gallery) requestSet(path string, video bool, token uint64) {
	g.applyWallpaperRequest(wallpaperRequest{path: path, video: video, token: token})
}

func (g *gallery) applyWaitingWallpaper() {
	if next := g.waitingApply; next != nil {
		g.waitingApply = nil
		if next.token != g.intent {
			g.finishCancelledRequest(*next)
		} else {
			g.applyWallpaperRequest(*next)
		}
	}
}

func (g *gallery) finishCancelledRequest(req wallpaperRequest) {
	if state := g.downloadsState[req.source]; req.source != "" && state.token == req.token {
		state.busy, state.message = false, "设置已取消"
		g.recordWallpaperState(req.source, state)
	}
}

func (g *gallery) applyWallpaperRequest(req wallpaperRequest) {
	if req.token != g.intent || g.stopped {
		return
	}
	state := downloadStatus{path: req.path, token: req.token, busy: true, message: "正在应用…"}
	if g.applying {
		if g.waitingApply != nil {
			g.finishCancelledRequest(*g.waitingApply)
		}
		g.waitingApply = &req
		state.message = "等待应用…"
		if req.source != "" {
			g.recordWallpaperState(req.source, state)
		}
		return
	}
	if req.source != "" {
		g.recordWallpaperState(req.source, state)
	}
	g.applying = true
	g.status = "正在应用壁纸…"
	finish := func(err error) {
		g.applying = false
		state.busy = false
		if err != nil {
			log.Printf("Set wallpaper: %v", err)
		}
		if req.token == g.intent {
			if err != nil {
				state.message = "设置失败，可重试"
				g.status = "设置壁纸失败：" + err.Error()
			} else {
				state.message = "应用成功"
				g.status = "已设置壁纸：" + filepath.Base(req.path)
			}
		} else {
			state.message = "设置已取消"
		}
		if req.source != "" && g.downloadsState[req.source].token == req.token {
			g.recordWallpaperState(req.source, state)
		}
		g.applyWaitingWallpaper()
		g.wake.Invalidate()
	}
	if req.video {
		if g.application == nil {
			finish(fmt.Errorf("desktop session unavailable"))
			return
		}
		g.application.Post(func() {
			if !g.stopped {
				if req.token != g.intent {
					finish(nil)
					return
				}
				g.startDesktopVideo(req.path, finish)
			}
		})
		return
	}
	if g.apply == nil {
		finish(fmt.Errorf("wallpaper service unavailable"))
		return
	}
	go func() {
		err := g.apply(req.path)
		g.post(func() {
			if err == nil {
				g.active = req.path
				g.dynamic.close()
				g.dynamic = nil
			}
			finish(err)
		})
	}()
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
