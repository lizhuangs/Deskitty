//go:build !windows && !darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrashLocalFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "wallpaper ' sample.jpg")
	trash := filepath.Join(directory, "recycled.jpg")
	payload := []byte("sample wallpaper")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	// 仅模拟命令协议；测试素材只在临时目录内移动，不使用用户回收站。
	gio := "#!/bin/sh\n[ \"$#\" = 3 ] && [ \"$1\" = trash ] && [ \"$2\" = -- ] || exit 9\n/bin/mv -- \"$3\" \"$DESKITTY_TEST_TRASH\"\n"
	if err := os.WriteFile(filepath.Join(directory, "gio"), []byte(gio), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", directory)
	t.Setenv("DESKITTY_TEST_TRASH", trash)
	if err := trashLocalFile(path); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(trash)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("recycled content = %q", got)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("selected file still exists: %v", err)
	}
}
