package app

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

func (l *localLibrary) watch(ctx context.Context) {
	var watcher *fsnotify.Watcher
	var events <-chan fsnotify.Event
	var failures <-chan error
	watchedRoot := ""
	fallback := false
	reset := func() {
		if watcher != nil {
			_ = watcher.Close()
			watcher = nil
		}
		events, failures = nil, nil
		l.mu.Lock()
		l.watchError = nil
		l.mu.Unlock()
		watchedRoot = l.Settings().LatestDirectory
		if watchedRoot == "" {
			return
		}
		var err error
		watcher, err = fsnotify.NewWatcher()
		if err == nil {
			err = addLibraryWatches(watcher, watchedRoot)
		}
		fallback = err != nil
		if watcher != nil {
			events, failures = watcher.Events, watcher.Errors
		}
		if err != nil {
			l.mu.Lock()
			l.watchError = fmt.Errorf(tr("目录监听不可用，已退回 5 秒轮询: %w"), err)
			l.mu.Unlock()
			l.notify()
		}
	}
	reset()
	defer func() {
		if watcher != nil {
			_ = watcher.Close()
		}
	}()
	l.pruneMissing("", nil)
	l.Refresh("")
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	cleanup := time.NewTicker(5 * time.Second)
	defer cleanup.Stop()
	var pending time.Time
	lastReconcile := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-l.wake:
			reset()
			pending = time.Now()
		case event, ok := <-events:
			if !ok {
				events = nil
				fallback = true
				continue
			}
			if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) != 0 {
				pending = time.Now()
			}
		case err, ok := <-failures:
			if !ok {
				failures = nil
				continue
			}
			fallback = true
			l.mu.Lock()
			l.watchError = fmt.Errorf(tr("目录监听错误，已退回 5 秒轮询: %w"), err)
			l.mu.Unlock()
			l.notify()
			pending = time.Now()
		case <-cleanup.C:
			l.pruneMissing("", nil)
		case now := <-ticker.C:
			if watchedRoot == "" {
				continue
			}
			// 每五秒对账也能发现尚未写入完整的新文件及重新挂载目录。
			due := now.Sub(lastReconcile) >= 5*time.Second
			if (!pending.IsZero() && now.Sub(pending) >= 500*time.Millisecond) || due {
				if fallback {
					reset()
				} else if watcher != nil {
					if err := addLibraryWatches(watcher, watchedRoot); err != nil {
						fallback = true
					}
				}
				l.Refresh(watchedRoot)
				pending = time.Time{}
				lastReconcile = now
			}
		}
	}
}

func addLibraryWatches(watcher *fsnotify.Watcher, root string) error {
	existing := make(map[string]bool)
	for _, path := range watcher.WatchList() {
		existing[path] = true
	}
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && !existing[path] {
			return watcher.Add(path)
		}
		return nil
	})
}
