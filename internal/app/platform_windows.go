package app

import (
	"path/filepath"
	"sync"

	"github.com/vivaui/viva/ui/video"
)

const sampleDirectory = `E:\images\wallpaper`

func (*desktopVideo) backgroundOverridden() bool { return false }

func initializePlatform() (func(), error) { return startMemoryDiagnostics(), nil }

func openVideoPlayer(path string) (*video.Player, func(), error) {
	recordMemoryDiagnostic("preview_open_begin", map[string]any{"file": filepath.Base(path)})
	player, err := video.Open(path)
	if err != nil {
		return nil, nil, err
	}
	activePreviewPlayers.Add(1)
	return player, sync.OnceFunc(func() {
		player.Close()
		activePreviewPlayers.Add(-1)
		recordMemoryDiagnostic("preview_closed", nil)
	}), nil
}
