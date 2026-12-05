package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var getProcessMemoryInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

var activeDesktopVideoPlayers atomic.Int64
var activePreviewPlayers atomic.Int64

// PROCESS_MEMORY_COUNTERS_EX，SIZE_T 字段随目标平台使用 uintptr。
type processMemoryCounters struct {
	Size, PageFaults                                                uint32
	PeakWorkingSet, WorkingSet, PeakPagedPool, PagedPool            uintptr
	PeakNonPagedPool, NonPagedPool, Pagefile, PeakPagefile, Private uintptr
}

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
	dir := filepath.Join(base, "Deskitty", "diagnostics")
	memoryDiagnostics.Lock()
	memoryDiagnostics.path = filepath.Join(dir, "memory.jsonl")
	memoryDiagnostics.Unlock()
	stop, done := make(chan struct{}), make(chan struct{})
	recordMemoryDiagnostic("startup", nil)
	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				recordMemoryDiagnostic("sample", nil)
			}
		}
	}()
	return func() { close(stop); <-done; recordMemoryDiagnostic("shutdown", nil) }
}

func recordMemoryDiagnostic(event string, fields map[string]any) {
	memoryDiagnostics.Lock()
	defer memoryDiagnostics.Unlock()
	if memoryDiagnostics.path == "" || memoryDiagnostics.disabled {
		return
	}
	if fields == nil {
		fields = make(map[string]any)
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	fields["time"], fields["event"], fields["pid"] = time.Now().Format(time.RFC3339Nano), event, os.Getpid()
	fields["go_heap_alloc"], fields["go_heap_inuse"] = mem.HeapAlloc, mem.HeapInuse
	fields["go_heap_idle"], fields["go_heap_released"] = mem.HeapIdle, mem.HeapReleased
	fields["go_sys"], fields["gc_count"], fields["goroutines"] = mem.Sys, mem.NumGC, runtime.NumGoroutine()
	fields["desktop_players"], fields["preview_players"] = activeDesktopVideoPlayers.Load(), activePreviewPlayers.Load()
	counters := processMemoryCounters{}
	counters.Size = uint32(unsafe.Sizeof(counters))
	ok, _, err := getProcessMemoryInfo.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&counters)), uintptr(counters.Size))
	if ok != 0 {
		fields["working_set"], fields["private_bytes"] = counters.WorkingSet, counters.Private
	} else {
		fields["process_memory_error"] = err.Error()
	}
	// 最多保留当前及上一份各约 1 MiB 的日志，避免诊断自身无限增长。
	path := memoryDiagnostics.path
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return
	}
	if info, err := os.Stat(path); err == nil && info.Size() >= 1<<20 {
		_ = os.Remove(path + ".previous")
		if os.Rename(path, path+".previous") != nil {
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
