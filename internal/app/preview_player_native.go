//go:build windows || darwin

package app

import "github.com/vivaui/viva/ui/video"

func (task *previewTask) loadPlayer(path string, ready playerReady) {
	task.postPlayer(func() (*video.Player, func(), error) {
		return openVideoPlayer(path)
	}, ready)
}
