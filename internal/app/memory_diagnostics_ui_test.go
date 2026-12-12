package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestMemoryDiagnosticsControlsToggleAndClear(t *testing.T) {
	previous := memoryDiagnostics.path
	t.Cleanup(func() { memoryDiagnostics.path = previous })
	memoryDiagnostics.path = filepath.Join(t.TempDir(), "memory.jsonl")
	if err := os.WriteFile(memoryDiagnostics.path, []byte("sample\n"), 0600); err != nil {
		t.Fatal(err)
	}
	enabled, message := true, ""
	queue := make(chan func(), 1)
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
		memoryDiagnosticsSettings(c, &enabled, &message, func(fn func()) bool { queue <- fn; return true })
	}})
	driver, err := app.NewDriver(ui.Configure(page, app.Config{Width: 540, Height: 580}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	clickGalleryControl(t, driver, "记录内存诊断日志", gfx.PointerButtonPrimary)
	if enabled {
		t.Fatal("checkbox must allow turning diagnostics off")
	}
	clickGalleryControl(t, driver, "清除诊断日志", gfx.PointerButtonPrimary)
	select {
	case apply := <-queue:
		apply()
	case <-time.After(time.Second):
		t.Fatal("clear did not post a result")
	}
	if !strings.Contains(message, "已清除") {
		t.Fatalf("clear feedback: %s", message)
	}
	entries, err := os.ReadDir(filepath.Dir(memoryDiagnostics.path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatal("clear button must delete the log")
	}
}
