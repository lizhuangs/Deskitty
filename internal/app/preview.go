package app

import (
	"path/filepath"
	"sync"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/video"
)

// 关闭窗口后仍等待媒体读取和播放器清理完成，供删除操作确认句柄已释放。
var previewTasks sync.Map

type previewTask struct {
	mu              sync.Mutex
	closed, working bool
	cleanup         func()
	stopDecoder     func()
	uiPost          func(func())
	callbacks       []func()
	done            chan struct{}
	once            sync.Once
}

func newPreviewTask(callbacks []func()) *previewTask {
	return &previewTask{working: true, callbacks: callbacks, done: make(chan struct{})}
}

func previewWorkDone(window *app.Window) bool {
	value, exists := previewTasks.Load(window)
	if !exists {
		return true
	}
	select {
	case <-value.(*previewTask).done:
		return true
	default:
		return false
	}
}

func (task *previewTask) isClosed() bool {
	task.mu.Lock()
	defer task.mu.Unlock()
	return task.closed
}

func (task *previewTask) finish(cleanup func()) {
	task.once.Do(func() {
		if cleanup != nil {
			cleanup()
		}
		for _, callback := range task.callbacks {
			callback()
		}
		close(task.done)
	})
}

func (task *previewTask) close() {
	task.mu.Lock()
	// 原生播放器关闭时可能重入 UI，不能再次等待正在执行的 finish。
	if task.closed {
		task.mu.Unlock()
		return
	}
	task.closed = true
	working, cleanup := task.working, task.cleanup
	task.mu.Unlock()
	if !working {
		if task.stopDecoder != nil {
			retireDecoder(task.stopDecoder, task.uiPost, func() { task.finish(cleanup) })
		} else if task.uiPost != nil {
			// OnClosed 已在 UI 线程，原生播放器必须在这里释放。
			task.finish(cleanup)
		} else {
			go task.finish(cleanup)
		}
	}
}

func (task *previewTask) loaded(cleanup func()) bool {
	task.mu.Lock()
	task.working = false
	task.cleanup = cleanup
	closed := task.closed
	task.mu.Unlock()
	if closed {
		if task.stopDecoder != nil {
			retireDecoder(task.stopDecoder, task.uiPost, func() { task.finish(cleanup) })
			return false
		}
		if task.uiPost != nil {
			task.uiPost(func() { task.finish(cleanup) })
		} else {
			task.finish(cleanup)
		}
	}
	return !closed
}

func registerPreviewTask(window *app.Window, task *previewTask) {
	previewTasks.Store(window, task)
	go func() { <-task.done; previewTasks.Delete(window) }()
}

func openVideoPreview(application *app.Application, path string, onClose ...func()) (*app.Window, error) {
	return openVideoPreviewWithFooter(application, path, nil, onClose...)
}

func openVideoPreviewWithFooter(application *app.Application, path string, footer func(ui.C), onClose ...func()) (*app.Window, error) {
	task := newPreviewTask(onClose)
	task.uiPost = application.Post
	var wake app.Invalidator
	var player *video.Player
	var seek ui.SliderState
	var window *app.Window
	status := tr("正在加载视频…")
	view := func(c ui.C) {
		if ui.Shortcut(c, 0, "escape") && window != nil {
			application.Post(window.Close)
		}
		ui.Column(c).Fill().Background(ui.RGB(20, 22, 25)).Children(func() {
			if footer != nil {
				defer footer(c)
			}
			if player == nil {
				ui.Column(c).FillWidth().Grow(1).Center().Children(func() { ui.Wrap(c, status).Color(ui.RGB(224, 226, 231)) })
				return
			}
			ui.Stack(c).Grow(1).FillWidth().Children(func() {
				video.View(c, tr("视频预览"), player).Fill()
				if player.Err() != nil {
					ui.Text(c, tr("无法播放此视频，请检查编码或文件是否损坏。")).Color(ui.RGB(224, 226, 231))
				}
			})
			ui.Row(c).FillWidth().Pad(12).Gap(12).Items(ui.Center).Children(func() {
				label := tr("播放")
				if player.Playing() {
					label = tr("暂停")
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
				slider := ui.Slider(c, &seek).Range(0, max(0.001, duration)).Grow(1).Label(tr("播放进度"))
				if slider.Disabled(duration <= 0).Changed() {
					player.Seek(time.Duration(float64(seek.Value) * float64(time.Second)))
				}
			})
		})
	}
	var err error
	window, err = ui.OpenWindow(application, app.Config{
		Title: filepath.Base(path) + tr(" — 视频预览"), Width: 1180, Height: 780,
		MinWidth: 360, MinHeight: 280, Invalidator: &wake, OnClosed: task.close,
	}, ui.PageConfig{View: view})
	if err != nil {
		return nil, err
	}
	registerPreviewTask(window, task)
	task.loadPlayer(path, func(loaded *video.Player, cleanup func(), err error) {
		if !task.loaded(cleanup) {
			return
		}
		wake.Post(func() {
			if task.isClosed() {
				return
			}
			if err != nil {
				status = tr("无法加载视频：") + err.Error()
				return
			}
			player = loaded
			player.Fit(video.Contain)
			player.SetMuted(true)
			player.Play()
		})
	})
	return window, nil
}
