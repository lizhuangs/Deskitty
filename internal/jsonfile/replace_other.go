//go:build !windows

package jsonfile

import "os"

func replaceFile(source, target string) error { return os.Rename(source, target) }
