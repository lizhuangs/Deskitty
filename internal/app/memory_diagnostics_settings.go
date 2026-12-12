package app

import (
	"errors"
	"os"
	"sync"
)

var memoryDiagnostics struct {
	sync.Mutex
	path       string
	disabled   bool
	queue      chan diagnosticEvent
	files      sync.Mutex
	generation uint64
}

func setMemoryDiagnosticsEnabled(enabled bool) {
	memoryDiagnostics.Lock()
	defer memoryDiagnostics.Unlock()
	memoryDiagnostics.disabled = !enabled
}

func memoryDiagnosticsLocation() string {
	memoryDiagnostics.Lock()
	defer memoryDiagnostics.Unlock()
	return memoryDiagnostics.path
}

func clearMemoryDiagnostics() error {
	memoryDiagnostics.files.Lock()
	defer memoryDiagnostics.files.Unlock()
	memoryDiagnostics.Lock()
	path := memoryDiagnostics.path
	// 已排队的旧事件不能在清除后重新生成日志。
	memoryDiagnostics.generation++
	memoryDiagnostics.Unlock()
	if path == "" {
		return errors.New(tr("日志位置不可用"))
	}
	archives, result := diagnosticArchives(path)
	paths := []string{path}
	for _, archive := range archives {
		paths = append(paths, archive.path)
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			result = errors.Join(result, err)
		}
	}
	return result
}
