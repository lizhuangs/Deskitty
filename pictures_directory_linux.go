package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func defaultPicturesDirectory() string {
	home, _ := os.UserHomeDir()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "xdg-user-dir", "PICTURES").Output(); err == nil {
		p := strings.TrimSpace(string(b))
		if filepath.IsAbs(p) && p != home {
			return p
		}
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	if b, err := os.ReadFile(filepath.Join(config, "user-dirs.dirs")); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "XDG_PICTURES_DIR=") {
				continue
			}
			p := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "XDG_PICTURES_DIR=")), "\"")
			p = strings.ReplaceAll(strings.ReplaceAll(p, "${HOME}", home), "$HOME", home)
			if filepath.IsAbs(p) && p != home {
				return p
			}
		}
	}
	for _, name := range []string{"Pictures", "图片"} {
		p := filepath.Join(home, name)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return filepath.Join(home, "Pictures")
}
