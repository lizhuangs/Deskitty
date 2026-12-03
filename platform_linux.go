package main

import (
	"os"
	"path/filepath"
)

var sampleDirectory = initialDirectory()

func initialDirectory() string {
	home, _ := os.UserHomeDir()
	pictures := filepath.Join(home, "Pictures")
	if info, err := os.Stat(pictures); err == nil && info.IsDir() {
		return pictures
	}
	return home
}
