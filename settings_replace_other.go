//go:build !windows

package main

import "os"

func replaceLibraryFile(source, target string) error { return os.Rename(source, target) }
