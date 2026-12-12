//go:build !windows

package app

import (
	"context"

	"github.com/vivaui/viva/app"
)

type desktopPreparation struct {
	open    func(*app.Application) (*desktopVideo, error)
	release func()
}

func (g *gallery) openDesktopAsync(path string, ready func(*desktopVideo, error)) {
	ctx, application := g.lifetime, g.application
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		prepared, err := prepareDesktopVideo(path)
		if err != nil {
			application.Post(func() { ready(nil, err) })
			return
		}
		prepared.dispatch(ctx, application.Post, func() {
			if !g.stopped {
				ready(prepared.open(application))
			}
		})
	}()
}

// 事件循环可能先于投递结束，取消时仍须释放预加载的原生资源。
func (p *desktopPreparation) dispatch(ctx context.Context, post func(func()), open func()) {
	cancelRelease := context.AfterFunc(ctx, p.release)
	post(func() {
		if !cancelRelease() {
			return
		}
		defer p.release()
		if ctx.Err() == nil {
			open()
		}
	})
}

func (g *gallery) prepareDesktopVideoSwitch(open func()) { open() }
