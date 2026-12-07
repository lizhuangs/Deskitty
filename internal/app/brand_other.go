//go:build !windows && !linux && !darwin

package app

import "github.com/vivaui/viva/app"

const desktopWindowClass = "deskitty"

func runningWindowIcon(string) app.WindowIcon { return app.WindowIcon{} }

func syncDesktopLogo(string) error { return nil }
