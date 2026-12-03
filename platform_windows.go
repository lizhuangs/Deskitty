package main

import "github.com/vivaui/viva/ui/video"

const sampleDirectory = `E:\images\wallpaper`

func (*desktopVideo) backgroundOverridden() bool { return false }

func initializePlatform() (func(), error) { return func() {}, nil }

func openVideoPlayer(path string) (*video.Player, func(), error) {
	player, err := video.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return player, func() { player.Close() }, nil
}
