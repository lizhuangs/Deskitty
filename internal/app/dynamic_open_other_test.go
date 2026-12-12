//go:build !windows

package app

import (
	"context"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
)

func TestDesktopPreparationRelease(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		released := make(chan struct{})
		p := desktopPreparation{release: func() { close(released) }}
		var posted func()
		opened := false
		p.dispatch(ctx, func(fn func()) { posted = fn }, func() { opened = true })
		if cancelled {
			cancel()
		} else {
			posted()
			cancel()
		}
		select {
		case <-released:
		case <-time.After(time.Second):
			t.Fatal("prepared asset leaked")
		}
		if cancelled {
			posted()
		}
		if opened == cancelled {
			t.Fatal("unexpected desktop player creation")
		}
	}
}

// 原生测试需要在挂接前检查会话的初始状态。
func openDesktopVideo(application *app.Application, path string) (*desktopVideo, error) {
	prepared, err := prepareDesktopVideo(path)
	if err != nil {
		return nil, err
	}
	defer prepared.release()
	return prepared.open(application)
}
