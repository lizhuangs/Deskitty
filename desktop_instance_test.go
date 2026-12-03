package main

import (
	"sync/atomic"
	"testing"
)

func TestDesktopInstanceActivatesExistingProcess(t *testing.T) {
	dir := t.TempDir()
	var calls atomic.Int32
	release, err := holdDesktopInstance(dir, "", func(directory string) {
		if directory != dir {
			t.Errorf("forwarded directory = %q, want %q", directory, dir)
		}
		calls.Add(1)
	})
	if err != nil || release == nil {
		t.Fatalf("claim instance: %v", err)
	}
	defer func() { release() }()
	secondary, err := holdDesktopInstance(dir, dir, func(string) { t.Error("secondary callback ran") })
	if secondary != nil {
		secondary()
	}
	if err != nil || secondary != nil || calls.Load() != 1 {
		t.Fatalf("secondary launch: error=%v, activation calls=%d", err, calls.Load())
	}
	release()
	release = func() {}
	again, err := holdDesktopInstance(dir, "", func(string) {})
	if err != nil || again == nil {
		t.Fatalf("claim after exit: %v", err)
	}
	defer again()
}
