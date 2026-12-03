package main

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

func defaultPicturesDirectory() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Pictures, 0); err == nil && p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	for _, name := range []string{"Pictures", "图片"} {
		p := filepath.Join(home, name)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return filepath.Join(home, "Pictures")
}
