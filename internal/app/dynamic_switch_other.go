//go:build !windows

package app

func (g *gallery) prepareDesktopVideoSwitch(open func()) { open() }
