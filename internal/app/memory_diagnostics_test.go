package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestMemoryDiagnosticsLoggingSwitchAndClear(t *testing.T) {
	previousPath, previousDisabled := memoryDiagnostics.path, memoryDiagnostics.disabled
	t.Cleanup(func() {
		memoryDiagnostics.path, memoryDiagnostics.disabled = previousPath, previousDisabled
	})
	memoryDiagnostics.path = filepath.Join(t.TempDir(), "diagnostics", "memory.jsonl")
	setMemoryDiagnosticsEnabled(true)
	recordMemoryDiagnostic("sample", nil)
	before, err := os.ReadFile(memoryDiagnostics.path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(before, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["event"] != "sample" || fields["go_heap_alloc"].(float64) <= 0 {
		t.Fatal("enabled diagnostics must write real runtime statistics")
	}
	setMemoryDiagnosticsEnabled(false)
	recordMemoryDiagnostic("disabled", nil)
	after, err := os.ReadFile(memoryDiagnostics.path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("disabled diagnostics must not append events")
	}
	if err := clearMemoryDiagnostics(); err != nil {
		t.Fatal(err)
	}
	setMemoryDiagnosticsEnabled(true)
	recordMemoryDiagnostic("resumed", nil)
	after, err = os.ReadFile(memoryDiagnostics.path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(after, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["event"] != "resumed" {
		t.Fatal("reenabling diagnostics must recreate the cleared log")
	}
}

func TestDiagnosticRotationKeepsNewestThirtyFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "memory.jsonl")
	previousPath, previousDisabled := memoryDiagnostics.path, memoryDiagnostics.disabled
	defer func() { memoryDiagnostics.path, memoryDiagnostics.disabled = previousPath, previousDisabled }()
	memoryDiagnostics.path = path
	setMemoryDiagnosticsEnabled(true)
	if err := os.WriteFile(path+".previous", []byte("legacy"), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 31; i++ {
		if err := os.WriteFile(path, []byte(strconv.Itoa(i)), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(path, 1<<20); err != nil {
			t.Fatal(err)
		}
		recordMemoryDiagnostic("sample", nil)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 30 {
		t.Fatalf("log count = %d, err = %v", len(entries), err)
	}
	for i := 3; i <= 31; i++ {
		number := strconv.Itoa(i)
		f, err := os.Open(path + "." + number)
		if err != nil {
			t.Fatal(err)
		}
		marker := make([]byte, len(number))
		_, err = f.Read(marker)
		f.Close()
		if err != nil || string(marker) != number {
			t.Fatalf("archive %s contains marker %q", number, marker)
		}
	}
	if err := clearMemoryDiagnostics(); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("files after clear = %v, err = %v", entries, err)
	}
}
