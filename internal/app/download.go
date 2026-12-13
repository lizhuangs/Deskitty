package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type downloadTask struct {
	done chan struct{}
	path string
	err  error
}
type DownloadManager struct {
	client                *OnlineClient
	CacheDir, DownloadDir string
	mu                    *sync.Mutex
	cacheMu               *cacheState
	tasks                 map[string]*downloadTask
	pins                  map[string]int
	slots                 chan struct{}
}

func NewDownloadManager(c *OnlineClient, cacheDir, downloadDir string) *DownloadManager {
	if cacheDir == "" {
		cacheDir, _ = os.UserCacheDir()
		cacheDir = filepath.Join(cacheDir, "Deskitty")
	}
	if downloadDir == "" {
		downloadDir = filepath.Join(defaultPicturesDirectory(), "Wallpapers")
	}
	return &DownloadManager{client: c, CacheDir: cacheDir, DownloadDir: downloadDir,
		mu: &sync.Mutex{}, cacheMu: &cacheState{}, pins: make(map[string]int),
		tasks: make(map[string]*downloadTask), slots: make(chan struct{}, 2)}
}

// WithDownloadDirectory 保留共享缓存保护，旧任务继续使用原下载目录。
func (m *DownloadManager) WithDownloadDirectory(dir string) *DownloadManager {
	if dir == "" {
		dir = filepath.Join(defaultPicturesDirectory(), "Wallpapers")
	}
	next := *m
	next.DownloadDir = dir
	next.tasks = make(map[string]*downloadTask)
	return &next
}
func (m *DownloadManager) folder(item OnlineItem, purpose string) string {
	kind := "static"
	if item.Type == 1 {
		kind = "dynamic"
	}
	if purpose == "full" {
		if item.quality != "" {
			return filepath.Join(m.DownloadDir, kind, item.quality)
		}
		return filepath.Join(m.DownloadDir, kind)
	}
	if purpose == "preview" && item.Type == 1 {
		purpose = "preview-hd"
	}
	if purpose != "cover" && item.quality != "" {
		return filepath.Join(m.CacheDir, purpose, kind, item.quality)
	}
	return filepath.Join(m.CacheDir, purpose, kind)
}
func onlineFileName(item OnlineItem) string {
	id := item.ID
	for _, c := range id {
		if c < '0' || c > '9' {
			return fmt.Sprintf("wallpaper_%x", sha256.Sum256([]byte(id)))
		}
	}
	return "wallpaper_" + id
}

func fullFileName(item OnlineItem) string {
	return safeWallpaperTitle(item.Title) + "_" + fullFileKey(item)
}

func fullFileKey(item OnlineItem) string {
	key := strings.TrimPrefix(onlineFileName(item), "wallpaper_")
	if len(key) > 64 {
		return fmt.Sprintf("%x", sha256.Sum256([]byte(item.ID)))
	}
	return key
}

func matchesDownloadStem(stem, id, key string) bool {
	return id != "" && (stem == id || strings.HasSuffix(stem, "_"+id) || strings.HasSuffix(stem, "_"+key))
}

func (m *DownloadManager) existing(item OnlineItem, purpose string) string {
	if purpose != "full" {
		m.cacheMu.Lock()
		defer m.cacheMu.Unlock()
	}
	folder := m.folder(item, purpose)
	entries, _ := os.ReadDir(folder)
	cacheName := onlineFileName(item)
	key := fullFileKey(item)
	for _, entry := range entries {
		name := entry.Name()
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		matches := stem == cacheName || purpose == "full" && matchesDownloadStem(stem, item.ID, key)
		if !entry.IsDir() && matches {
			p := filepath.Join(folder, name)
			if validateMediaFile(p, item.Type == 1 && purpose != "cover") == nil {
				if purpose != "full" {
					now := time.Now()
					_ = os.Chtimes(p, now, now)
				}
				return p
			}
		}
	}
	return ""
}
func (m *DownloadManager) FullPath(item OnlineItem) string { return m.existing(item, "full") }
func (m *DownloadManager) Fetch(ctx context.Context, item OnlineItem, purpose string, progress func(int64, int64)) (string, error) {
	if purpose == "full" {
		if err := ValidateDownloadDirectory(m.CacheDir, m.DownloadDir); err != nil {
			return "", err
		}
	}
	if purpose != "full" && purpose != "preview" && purpose != "cover" {
		return "", fmt.Errorf("unknown media purpose %q", purpose)
	}
	if p := m.existing(item, purpose); p != "" {
		return p, nil
	}
	key := fmt.Sprintf("%d/%s/%s/%s", item.Type, item.ID, purpose, item.quality)
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		m.mu.Lock()
		if task := m.tasks[key]; task != nil {
			m.mu.Unlock()
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-task.done:
				if ctx.Err() == nil && (errors.Is(task.err, context.Canceled) || errors.Is(task.err, context.DeadlineExceeded)) {
					continue
				}
				return task.path, task.err
			}
		}
		task := &downloadTask{done: make(chan struct{})}
		m.tasks[key] = task
		m.mu.Unlock()
		task.path, task.err = m.fetch(ctx, item, purpose, progress)
		m.mu.Lock()
		delete(m.tasks, key)
		close(task.done)
		m.mu.Unlock()
		return task.path, task.err
	}
}
func (m *DownloadManager) fetch(ctx context.Context, item OnlineItem, purpose string, progress func(int64, int64)) (string, error) {
	select {
	case m.slots <- struct{}{}:
		defer func() { <-m.slots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	url := item.CoverURL
	if purpose != "cover" {
		detail, err := m.client.Detail(ctx, item.ID)
		if err != nil {
			return "", err
		}
		url = detail.CosURL
		if item.quality != "" {
			url = fullWallpaperURL(detail, item)
		} else if purpose == "full" {
			url = fullWallpaperURL(detail, item)
			if strings.TrimSpace(item.Title) == "" {
				item.Title = detail.Title
			}
		} else if item.Type == 1 {
			for _, u := range []string{
				detail.Resolutions["url_1080p"], item.Resolutions["url_1080p"],
				detail.PreviewURL, detail.Resolutions["url_preview"], item.PreviewURL, item.Resolutions["url_preview"],
			} {
				if strings.TrimSpace(u) != "" {
					url = u
					break
				}
			}
		}
	}
	if url == "" {
		return "", fmt.Errorf("media URL unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	name := onlineFileName(item)
	if purpose == "full" {
		name = fullFileName(item)
	}
	path, err := downloadMedia(ctx, m.client.HTTP, url, m.folder(item, purpose), name, item.Type == 1 && purpose != "cover", progress)
	if err == nil && purpose != "full" {
		m.trimMediaCache()
	}
	return path, err
}

func fullWallpaperURL(detail, item OnlineItem) string {
	if item.quality != "" {
		if url := detail.Resolutions[item.quality]; url != "" {
			return url
		}
		return item.Resolutions[item.quality]
	}
	resolutions := []string{"url_4k", "url_2k"}
	if item.Type == 1 {
		resolutions = append(resolutions, "url_1080p")
	}
	for _, quality := range resolutions {
		for _, url := range []string{detail.Resolutions[quality], item.Resolutions[quality]} {
			if strings.TrimSpace(url) != "" {
				return url
			}
		}
	}
	return detail.CosURL
}
