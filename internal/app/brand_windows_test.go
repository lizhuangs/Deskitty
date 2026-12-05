package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopLogoFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Deskitty-desktop.ico")
	data, err := brandFiles.ReadFile("brandicons/07.ico")
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := updateDesktopIconFile(path, data); err != nil || changed {
		t.Fatalf("missing shortcut: %v %v", changed, err)
	}
	if err := os.WriteFile(path, []byte("initial"), 0600); err != nil {
		t.Fatal(err)
	}
	if changed, err := updateDesktopIconFile(path, data); err != nil || !changed {
		t.Fatalf("first update: %v %v", changed, err)
	}
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(actual, data) {
		t.Fatal("incorrect desktop icon", err)
	}
	if changed, err := updateDesktopIconFile(path, data); err != nil || changed {
		t.Fatalf("repeated update: %v %v", changed, err)
	}
}
