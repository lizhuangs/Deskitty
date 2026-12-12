package app

import (
	"errors"
	"os"
)

// 仅清理已确认不存在的路径，临时读取错误时保留索引。
func (l *localLibrary) pruneMissing(scope string, selected map[string]bool) map[string]bool {
	all := scope == ""
	if scope == "@downloads" {
		scope = ""
	}
	l.mu.Lock()
	ctx := l.ctx
	paths := make(map[string]bool)
	for directory, entries := range l.entries {
		if all || directory == scope {
			for _, entry := range entries {
				if selected == nil || selected[entry.Path] {
					paths[entry.Path] = true
				}
			}
		}
	}
	l.mu.Unlock()

	missing := make(map[string]bool)
	for path := range paths {
		if ctx.Err() != nil {
			return missing
		}
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			missing[path] = true
		}
	}
	if len(missing) == 0 {
		return missing
	}

	l.persistMu.Lock()
	// 等待其他写入时文件可能已重新下载，提交前再确认一次。
	for path := range missing {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			delete(missing, path)
		}
	}
	changed := len(missing) > 0 && ctx.Err() == nil
	if changed {
		l.mu.Lock()
		l.lastError = l.removeIndexedPathsLocked(missing)
		changed = l.lastError == nil
		l.mu.Unlock()
	}
	l.persistMu.Unlock()
	if changed {
		l.notify()
	}
	return missing
}
