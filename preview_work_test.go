package main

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
