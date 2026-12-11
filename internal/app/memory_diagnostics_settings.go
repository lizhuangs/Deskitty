package app

import (
	"errors"
	"os"
	"sync"
)

var memoryDiagnostics struct {
	sync.Mutex
	path     string
	disabled bool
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
	memoryDiagnostics.Lock()
	defer memoryDiagnostics.Unlock()
	if memoryDiagnostics.path == "" {
		return errors.New(tr("日志位置不可用"))
	}
	archives, result := diagnosticArchives(memoryDiagnostics.path)
	paths := []string{memoryDiagnostics.path}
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
