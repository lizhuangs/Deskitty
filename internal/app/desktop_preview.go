package app

import (
	"context"
	"time"
)

const desktopPreviewDuration = 10 * time.Second

type desktopPreviewTrial struct {
	cancel       context.CancelFunc
	confirm      func()
	closeLayer   func()
	closeControl func()
	restore      func() error
}

// 原生调用期间可能重入并取消预览，过期的窗口不能留给下一次预览。
func (g *gallery) adoptTrialWindow(trial *desktopPreviewTrial, slot *func(), closeWindow func()) bool {
	if g.stopped || g.desktopTrial != trial {
		closeWindow()
		return false
	}
	*slot = closeWindow
	return true
}

func (g *gallery) cancelDesktopPreview() {
	trial := g.desktopTrial
	if trial == nil {
		return
	}
	g.desktopTrial = nil
	trial.cancel()
	if trial.closeControl != nil {
		trial.closeControl()
	}
	if trial.closeLayer != nil {
		trial.closeLayer()
	}
	if trial.restore != nil {
		if err := trial.restore(); err != nil {
			g.status = tr("恢复桌面窗口失败：") + err.Error()
		}
	}
}

func desktopPreviewSeconds(deadline, now time.Time) int {
	return max(0, int((deadline.Sub(now)+time.Second-1)/time.Second))
}

func (g *gallery) finishDesktopTrial(trial *desktopPreviewTrial, confirm func()) {
	if g.desktopTrial != trial || trial == nil {
		return
	}
	g.cancelDesktopPreview()
	if !g.stopped && confirm != nil {
		confirm()
	}
	g.wake.Invalidate()
}
