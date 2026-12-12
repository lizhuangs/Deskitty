package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDarwinDesktopVideoRejectsInvalidPaths(t *testing.T) {
	dir := t.TempDir()
	session, err := openDesktopVideo(nil, filepath.Join(dir, "missing.mp4"))
	if session != nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing video: session=%v err=%v", session, err)
	}
	if session, err = openDesktopVideo(nil, dir); session != nil || err == nil {
		t.Fatalf("directory: session=%v err=%v", session, err)
	}
	session.close()
	empty := filepath.Join(dir, "empty.mp4")
	if err := os.WriteFile(empty, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if prepared, err := prepareDesktopVideo(empty); prepared != nil || err == nil {
		t.Fatal("empty video should fail before creating desktop windows")
	}
}

func TestDarwinMissingVideoThumbnailFails(t *testing.T) {
	bitmap, err := videoThumbnail(filepath.Join(t.TempDir(), "missing.mp4"), 80)
	if err == nil || len(bitmap.Pix) != 0 {
		t.Fatalf("videoThumbnail = (%v, %v), want an empty bitmap and error", bitmap, err)
	}
}

func TestDarwinTrashRejectsDirectories(t *testing.T) {
	path := t.TempDir()
	if err := trashLocalFile(path); err == nil {
		t.Fatal("expected trashLocalFile to reject directories")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("directory was changed: %v", err)
	}
}
