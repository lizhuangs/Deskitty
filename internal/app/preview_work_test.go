package app

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
)

func TestPreviewWorkWaitsForCleanup(t *testing.T) {
	var cleanupComplete atomic.Bool
	var callbackComplete atomic.Bool
	task := newPreviewTask([]func(){func() { callbackComplete.Store(cleanupComplete.Load()) }})
	window := new(app.Window)
	registerPreviewTask(window, task)
	if !task.loaded(func() { cleanupComplete.Store(true) }) {
		t.Fatal("open preview must accept loaded media")
	}
	task.close()
	select {
	case <-task.done:
	case <-time.After(time.Second):
		t.Fatal("preview cleanup did not complete")
	}
	if !previewWorkDone(window) || !callbackComplete.Load() {
		t.Fatal("completion must follow file cleanup and release callbacks")
	}
}

func TestPreviewWorkReleasesMediaLoadedAfterClose(t *testing.T) {
	var cleanupComplete atomic.Bool
	task := newPreviewTask(nil)
	window := new(app.Window)
	registerPreviewTask(window, task)
	task.close()
	if previewWorkDone(window) {
		t.Fatal("closing window must wait for media reading")
	}
	if task.loaded(func() { cleanupComplete.Store(true) }) {
		t.Fatal("closed window must discard loaded media")
	}
	if !previewWorkDone(window) || !cleanupComplete.Load() {
		t.Fatal("late media must release handles before delete may continue")
	}
}

func TestPreviewWorkCleansUpOnWindowThread(t *testing.T) {
	task := newPreviewTask(nil)
	var posted []func()
	task.uiPost = func(fn func()) { posted = append(posted, fn) }
	cleaned := false
	task.loaded(func() { cleaned = true })
	task.close()
	if !cleaned {
		t.Fatal("window close must release native player on its calling UI thread")
	}
	select {
	case <-task.done:
	default:
		t.Fatal("completion must follow native cleanup")
	}
	if len(posted) != 0 {
		t.Fatal("UI-thread close must not defer native cleanup")
	}
}

func TestPreviewWorkReentrantClose(t *testing.T) {
	var cleanups, callbacks int
	task := newPreviewTask([]func(){func() { callbacks++ }})
	task.uiPost = func(fn func()) { fn() }
	task.loaded(func() {
		cleanups++
		// 模拟原生播放器释放过程中触发窗口重绘，再次请求关闭。
		task.close()
	})
	go task.close()
	select {
	case <-task.done:
		if cleanups != 1 || callbacks != 1 {
			t.Fatalf("cleanups=%d callbacks=%d", cleanups, callbacks)
		}
	case <-time.After(time.Second):
		t.Fatal("reentrant close blocked player cleanup")
	}
}

func TestPreviewWorkDispatchesLateCleanupToWindowThread(t *testing.T) {
	task := newPreviewTask(nil)
	var posted []func()
	task.uiPost = func(fn func()) { posted = append(posted, fn) }
	task.close()
	cleaned := false
	task.loaded(func() { cleaned = true })
	if cleaned || len(posted) != 1 {
		t.Fatal("late native cleanup must be posted to UI thread")
	}
	posted[0]()
	if !cleaned {
		t.Fatal("posted cleanup must release native player")
	}
	select {
	case <-task.done:
	default:
		t.Fatal("cleanup must signal completion")
	}
}
