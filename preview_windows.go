package main

import (
	"path/filepath"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/video"
)

func openImagePreview(application *app.Application, path string) (*app.Window, error) {
	var wake app.Invalidator
	var bitmap gfx.Bitmap
	var window *app.Window
	status := "正在读取图片…"
	view := func(c ui.C) {
		if ui.Shortcut(c, 0, "escape") && window != nil {
			application.Post(window.Close)
		}
		bounds := c.Bounds()
		ui.Column(c).Fill().Center().Pad(16).Background(ui.RGB(20, 22, 25)).Children(func() {
			if bitmap.Pix == nil {
				ui.Wrap(c, status).Color(ui.RGB(224, 226, 231))
				return
			}
			showImage(c, bitmap, max(1, bounds.Width-32), max(1, bounds.Height-32))
		})
	}
	var err error
	window, err = ui.OpenWindow(application, app.Config{
		Title: filepath.Base(path) + " — 图片预览", Width: 1180, Height: 780,
		MinWidth: 360, MinHeight: 280, Invalidator: &wake,
	}, ui.PageConfig{View: view})
	if err != nil {
		return nil, err
	}
	go func() {
		image, err := loadBitmap(path, 3840)
		wake.Post(func() {
			bitmap = image
			if err != nil {
				status = "无法读取图片。文件可能已移动、损坏或超出尺寸限制。"
			}
		})
	}()
	return window, nil
}

func openVideoPreview(application *app.Application, path string) (*app.Window, error) {
	player, err := video.Open(path)
	if err != nil {
		return nil, err
	}
	player.Fit(video.Contain)
	player.SetMuted(true)
	var seek ui.SliderState
	var window *app.Window
	view := func(c ui.C) {
		if ui.Shortcut(c, 0, "escape") && window != nil {
			application.Post(window.Close)
		}
		ui.Column(c).Fill().Background(ui.RGB(20, 22, 25)).Children(func() {
			ui.Stack(c).Grow(1).FillWidth().Children(func() {
				video.View(c, "视频预览", player).Fill()
				if player.Err() != nil {
					ui.Text(c, "无法播放此视频，请检查编码或文件是否损坏。").Color(ui.RGB(224, 226, 231))
				}
			})
			ui.Row(c).FillWidth().Pad(12).Gap(12).Items(ui.Center).Children(func() {
				label := "播放"
				if player.Playing() {
					label = "暂停"
				}
				if ui.Button(c, label).Clicked() {
					if player.Playing() {
						player.Pause()
					} else {
						if player.State() == video.Ended {
							player.Seek(0)
						}
						player.Play()
					}
				}
				duration := float32(player.Duration().Seconds())
				if !seek.Dragging() {
					seek.Value = float32(player.Position().Seconds())
				}
				slider := ui.Slider(c, &seek).Range(0, max(0.001, duration)).Grow(1).Label("播放进度")
				if slider.Disabled(duration <= 0).Changed() {
					player.Seek(time.Duration(float64(seek.Value) * float64(time.Second)))
				}
			})
		})
	}
	window, err = ui.OpenWindow(application, app.Config{
		Title: filepath.Base(path) + " — 视频预览", Width: 1180, Height: 780,
		MinWidth: 360, MinHeight: 280, OnClosed: func() { player.Close() },
	}, ui.PageConfig{View: view})
	if err != nil {
		player.Close()
		return nil, err
	}
	player.Play()
	return window, nil
}
