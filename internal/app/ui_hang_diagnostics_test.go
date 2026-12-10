package app

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestUIHangDiagnosticRecordsOnceAndRearms(t *testing.T) {
	prevPath, prevDisabled := memoryDiagnostics.path, memoryDiagnostics.disabled
	defer func() {
		memoryDiagnostics.path, memoryDiagnostics.disabled = prevPath, prevDisabled
	}()
	path := filepath.Join(t.TempDir(), "memory.jsonl")
	memoryDiagnostics.path = path
	setMemoryDiagnosticsEnabled(true)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		posted := make(chan func(), 1)
		go watchUIResponsiveness(ctx, func(fn func()) { posted <- fn })
		ack := <-posted
		ack()
		for count := 1; count <= 2; count++ {
			ack = <-posted
			time.Sleep(20 * time.Second)
			synctest.Wait()
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := bytes.Split(bytes.TrimSpace(data), []byte("\n"))
			if len(lines) != count {
				t.Fatalf("got %d events, want %d", len(lines), count)
			}
			var event struct {
				Event   string
				Stacks  string `json:"go_stacks"`
				Elapsed int    `json:"unresponsive_ms"`
			}
			if err := json.Unmarshal(lines[count-1], &event); err != nil {
				t.Fatal(err)
			}
			if event.Event != "ui_unresponsive" || event.Elapsed < 5000 ||
				!strings.Contains(event.Stacks, "watchUIResponsiveness") {
				t.Fatal("expected a timed UI hang with a Go stack")
			}
			ack()
		}
	})
}
