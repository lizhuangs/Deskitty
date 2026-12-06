//go:build !windows

package app

import "errors"

func startInstaller(string) error { return errors.New("Windows installer requires Windows") }
