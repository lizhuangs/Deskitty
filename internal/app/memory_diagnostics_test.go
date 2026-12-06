package app

import (
	"encoding/json"
	"os"
	"path/filepath"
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
