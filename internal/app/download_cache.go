package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type cacheState struct {
	sync.Mutex
	retry *time.Timer
}

const mediaCacheLimit = 512 << 20

func (m *DownloadManager) trimMediaCache() {
	m.trimCache(mediaCacheLimit, true)
}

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
	m.trimCache(limit, false)
}

func (m *DownloadManager) trimCache(limit int64, retry bool) {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	type cached struct {
		path     string
		purpose  string
		size     int64
		modified time.Time
	}
	var entries []cached
	var total int64
	counts := make(map[string]int)
	limits := map[string]int{"cover": 256, "preview-hd": 20}
	for _, purpose := range []string{"preview", "preview-hd", "cover"} {
		_ = filepath.WalkDir(filepath.Join(m.CacheDir, purpose), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.HasSuffix(path, ".part") {
				return nil
			}
			st, err := d.Info()
			if err != nil || !st.Mode().IsRegular() {
				return nil
			}
			total += st.Size()
			counts[purpose]++
			entries = append(entries, cached{path, purpose, st.Size(), st.ModTime()})
			return nil
		})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].modified.Before(entries[j].modified) })
	remove := func(entry cached) {
		if time.Since(entry.modified) < time.Minute {
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.pins[entry.path] > 0 {
			return
		}
		info, err := os.Lstat(entry.path)
		if err == nil && info.ModTime().Equal(entry.modified) && os.Remove(entry.path) == nil {
			total -= entry.size
			counts[entry.purpose]--
		}
	}
	// 先处理数量超标的类别，避免为了大量小封面误删高清预览。
	for i, entry := range entries {
		if maxCount, ok := limits[entry.purpose]; ok && counts[entry.purpose] > maxCount {
			remove(entry)
			entries[i].path = ""
		}
	}
	for _, entry := range entries {
		if total <= limit {
			break
		}
		if entry.path != "" {
			remove(entry)
		}
	}
	// 大批下载可能都处于绑定保护期，停止浏览后也要再检查一次。
	if retry && (total > limit || counts["cover"] > limits["cover"] || counts["preview-hd"] > limits["preview-hd"]) {
		if m.cacheMu.retry == nil {
			m.cacheMu.retry = time.AfterFunc(time.Minute, func() { m.TrimCache(mediaCacheLimit) })
		} else {
			m.cacheMu.retry.Reset(time.Minute)
		}
	}
}
