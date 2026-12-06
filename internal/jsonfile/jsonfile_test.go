package jsonfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAndRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "state.json")
	var state string
	if err := Read(path, &state); err != nil || state != "" {
		t.Fatalf("read missing file: state=%q, err=%v", state, err)
	}
	for _, want := range []string{"initial", "updated"} {
		if err := Write(path, want); err != nil {
			t.Fatal(err)
		}
		if err := Read(path, &state); err != nil || state != want {
			t.Fatalf("read state: got %q, want %q, err=%v", state, want, err)
		}
	}
	if err := Write(path, make(chan int)); err == nil {
		t.Fatal("expected unsupported JSON value to fail")
	}
	if err := Read(path, &state); err != nil || state != "updated" {
		t.Fatalf("read after failed write: state=%q, err=%v", state, err)
	}
}

func TestReadRecoversBackupAndPreservesCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := Write(path+".previous", "backup"); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := Read(path, &state); err != nil || state != "backup" {
		t.Fatalf("recover backup: state=%q, err=%v", state, err)
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Read(path, &state); err == nil {
		t.Fatal("expected corrupt JSON to fail")
	}
	matches, err := filepath.Glob(path + ".corrupt-*")
	if err != nil || len(matches) != 1 {
		t.Fatalf("find preserved file: matches=%v, err=%v", matches, err)
	}
}

func TestReadAndWriteRejectUnusablePaths(t *testing.T) {
	dir := t.TempDir()
	var state string
	if err := Read(dir, &state); err == nil {
		t.Fatal("expected reading a directory to fail")
	}
	if err := Write(dir, "state"); err == nil {
		t.Fatal("expected replacing a directory to fail")
	}
	file := filepath.Join(dir, "file")
	if err := Write(file, "state"); err != nil {
		t.Fatal(err)
	}
	if err := Write(filepath.Join(file, "state.json"), "state"); err == nil {
		t.Fatal("expected writing under a file to fail")
	}
}
