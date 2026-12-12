package app

import "sync"

// FFmpeg 的回收在后台执行。事件循环结束后，剩余的播放器由退出线程收尾。
var retiringDecoders sync.Map

func retireDecoder(stop func(), post func(func()), finish func()) {
	stopped := make(chan struct{})
	retiringDecoders.Store(stopped, finish)
	go func() {
		stop()
		close(stopped)
		post(func() { finishDecoder(stopped) })
	}()
}

func finishDecoder(stopped chan struct{}) {
	if finish, ok := retiringDecoders.LoadAndDelete(stopped); ok {
		finish.(func())()
	}
}

func drainDecoders() {
	retiringDecoders.Range(func(key, _ any) bool {
		stopped := key.(chan struct{})
		<-stopped
		finishDecoder(stopped)
		return true
	})
}
