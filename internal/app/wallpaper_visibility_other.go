//go:build !windows

package app

func (*gallery) updatePlaybackVisibility(*desktopVideo) {}

func desktopInactive() bool { return false }
