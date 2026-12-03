package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Pin 保持正在预览的缓存，返回幂等释放函数。
func (m *DownloadManager) Pin(path string) func() {
	m.mu.Lock()
	if m.pins == nil {
		m.pins = make(map[string]int)
	}
	m.pins[path]++
	m.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			m.pins[path]--
			if m.pins[path] <= 0 {
				delete(m.pins, path)
			}
			m.mu.Unlock()
		})
	}
}

// TrimCache 仅清理预览与封面目录；最近一分钟的文件留给界面完成绑定。
func (m *DownloadManager) TrimCache(limit int64) {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	type cached struct {
		path     string
		size     int64
		modified time.Time
	}
	var entries []cached
	var total int64
	for _, purpose := range []string{"preview", "cover"} {
		_ = filepath.WalkDir(filepath.Join(m.CacheDir, purpose), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.HasSuffix(path, ".part") {
				return nil
			}
			st, err := d.Info()
			if err != nil || !st.Mode().IsRegular() {
				return nil
			}
			total += st.Size()
			entries = append(entries, cached{path, st.Size(), st.ModTime()})
			return nil
		})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].modified.Before(entries[j].modified) })
	for _, entry := range entries {
		if total <= limit {
			return
		}
		info, err := os.Stat(entry.path)
		if err != nil || time.Since(info.ModTime()) < time.Minute {
			continue
		}
		m.mu.Lock()
		pinned := m.pins[entry.path] > 0
		if pinned {
			m.mu.Unlock()
			continue
		}
		if os.Remove(entry.path) == nil {
			total -= entry.size
		}
		m.mu.Unlock()
	}
}
