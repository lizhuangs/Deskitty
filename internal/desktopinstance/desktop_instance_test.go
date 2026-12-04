package desktopinstance

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestHoldRejectsUnusablePaths(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "desktop.lock"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{file, dir} {
		release, err := Hold(path, "", func(string) {})
		if release != nil {
			release()
		}
		if err == nil || release != nil {
			t.Fatalf("expected invalid instance path %q to fail, got %v", path, err)
		}
	}
}

func TestDesktopInstanceActivatesExistingProcess(t *testing.T) {
	dir := t.TempDir()
	var calls atomic.Int32
	release, err := Hold(dir, "", func(directory string) {
		if directory != dir {
			t.Errorf("forwarded directory = %q, want %q", directory, dir)
		}
		calls.Add(1)
	})
	if err != nil || release == nil {
		t.Fatalf("claim instance: %v", err)
	}
	defer func() { release() }()
	secondary, err := Hold(dir, dir, func(string) { t.Error("secondary callback ran") })
	if secondary != nil {
		secondary()
	}
	if err != nil || secondary != nil || calls.Load() != 1 {
		t.Fatalf("secondary launch: error=%v, activation calls=%d", err, calls.Load())
	}
	release()
	release = func() {}
	again, err := Hold(dir, "", func(string) {})
	if err != nil || again == nil {
		t.Fatalf("claim after exit: %v", err)
	}
	defer again()
}
