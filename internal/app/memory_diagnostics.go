package app

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"
)

var activeDesktopVideoPlayers atomic.Int64
var activePreviewPlayers atomic.Int64

func startMemoryDiagnostics() func() {
	// 在启动采样前读取偏好，避免已关闭诊断的用户重启时仍写入启动记录。
	var settings appSettings
	if config, err := os.UserConfigDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(config, "Deskitty", "settings.json")); err == nil {
			_ = json.Unmarshal(data, &settings)
		}
	}
	setMemoryDiagnosticsEnabled(!settings.Wallpaper.DiagnosticsDisabled)
	base, err := os.UserCacheDir()
	if err != nil {
		return func() {}
	}
	return startDiagnosticWriter(filepath.Join(base, "Deskitty", "diagnostics", "memory.jsonl"))
}

type diagnosticEvent struct {
	fields     map[string]any
	generation uint64
}

func startDiagnosticWriter(path string) func() {
	queue := make(chan diagnosticEvent, 64)
	memoryDiagnostics.Lock()
	memoryDiagnostics.path = path
	memoryDiagnostics.queue = queue
	memoryDiagnostics.Unlock()
	done := make(chan struct{})
	recordMemoryDiagnostic("startup", nil)
	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case event, ok := <-queue:
				if !ok {
					return
				}
				writeDiagnostic(path, event)
			case <-ticker.C:
				recordMemoryDiagnostic("sample", nil)
			}
		}
	}()
	return func() {
		memoryDiagnostics.Lock()
		memoryDiagnostics.path = ""
		memoryDiagnostics.queue = nil
		close(queue)
		memoryDiagnostics.Unlock()
		<-done
		memoryDiagnostics.Lock()
		enabled, generation := !memoryDiagnostics.disabled, memoryDiagnostics.generation
		memoryDiagnostics.Unlock()
		if enabled {
			writeDiagnostic(path, newDiagnosticEvent("shutdown", nil, generation))
		}
	}
}

func recordMemoryDiagnostic(event string, fields map[string]any) {
	memoryDiagnostics.Lock()
	path, queue := memoryDiagnostics.path, memoryDiagnostics.queue
	if path == "" || memoryDiagnostics.disabled {
		memoryDiagnostics.Unlock()
		return
	}
	// 普通采样不能占满队列，留出位置记录 UI 卡死现场。
	if queue != nil && len(queue) >= cap(queue)-1 && event != "ui_unresponsive" {
		memoryDiagnostics.Unlock()
		return
	}
	entry := newDiagnosticEvent(event, fields, memoryDiagnostics.generation)
	if queue != nil {
		select {
		case queue <- entry:
		default:
		}
	}
	memoryDiagnostics.Unlock()
	if queue == nil {
		writeDiagnostic(path, entry)
	}
}

func newDiagnosticEvent(event string, fields map[string]any, generation uint64) diagnosticEvent {
	fields = maps.Clone(fields)
	if fields == nil {
		fields = make(map[string]any)
	}
	fields["time"], fields["event"], fields["pid"] = time.Now().Format(time.RFC3339Nano), event, os.Getpid()
	if runtime.GOOS == "windows" {
		fields["desktop_players"], fields["preview_players"] = activeDesktopVideoPlayers.Load(), activePreviewPlayers.Load()
	}
	return diagnosticEvent{fields, generation}
}

func writeDiagnostic(path string, event diagnosticEvent) {
	memoryDiagnostics.files.Lock()
	defer memoryDiagnostics.files.Unlock()
	memoryDiagnostics.Lock()
	stale := event.generation != memoryDiagnostics.generation
	memoryDiagnostics.Unlock()
	if stale {
		return
	}
	fields := event.fields
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	fields["go_heap_alloc"], fields["go_heap_inuse"] = mem.HeapAlloc, mem.HeapInuse
	fields["go_heap_idle"], fields["go_heap_released"] = mem.HeapIdle, mem.HeapReleased
	fields["go_sys"], fields["gc_count"], fields["goroutines"] = mem.Sys, mem.NumGC, runtime.NumGoroutine()
	appendProcessMemory(fields)
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return
	}
	if info, err := os.Stat(path); err == nil && info.Size() >= 1<<20 {
		if rotateDiagnosticLog(path) != nil {
			return
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer file.Close()
	_ = json.NewEncoder(file).Encode(fields)
}
