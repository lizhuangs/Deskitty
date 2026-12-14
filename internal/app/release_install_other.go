//go:build !windows && !linux

package app

import "errors"

func startInstaller(string) error { return errors.New("Windows installer requires Windows") }

func matchesInstaller(string, string) bool { return false }
