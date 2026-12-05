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
		return errors.New("日志位置不可用")
	}
	var result error
	for _, path := range []string{memoryDiagnostics.path, memoryDiagnostics.path + ".previous"} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			result = errors.Join(result, err)
		}
	}
	return result
}
