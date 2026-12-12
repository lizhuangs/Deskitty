package app

import "github.com/vivaui/viva/ui/video"

type playerReady func(*video.Player, func(), error)

// 仅在 UI 线程创建和发布 Viva 播放器。取消后也必须通知调用方释放缓存引用。
func (task *previewTask) postPlayer(open func() (*video.Player, func(), error), ready playerReady) {
	task.uiPost(func() {
		if task.isClosed() {
			ready(nil, nil, nil)
			return
		}
		ready(open())
	})
}
