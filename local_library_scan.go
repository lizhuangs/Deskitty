package main

import (
	"context"
	"errors"
	"image"
	"io"
	"os"
	"reflect"
	"time"
)

func (l *localLibrary) Status() string {
	if err := l.LastError(); err != nil {
		return err.Error()
	}
	return ""
}

func (l *localLibrary) Refresh(scope string) {
	l.mu.Lock()
	if l.refreshPending == nil {
		l.refreshPending = make(map[string]bool)
	}
	l.refreshPending[scope] = true
	if l.refreshing {
		l.mu.Unlock()
		return
	}
	l.refreshing = true
	l.mu.Unlock()
	go func() {
		for {
			l.mu.Lock()
			if len(l.refreshPending) == 0 || l.ctx.Err() != nil {
				l.refreshing = false
				l.refreshPending = nil
				l.mu.Unlock()
				return
			}
			next := ""
			if l.refreshPending[""] {
				clear(l.refreshPending)
			} else {
				for path := range l.refreshPending {
					next = path
					delete(l.refreshPending, path)
					break
				}
			}
			ctx := l.ctx
			l.mu.Unlock()
			l.refresh(ctx, next)
		}
	}()
}

func (l *localLibrary) refresh(ctx context.Context, scope string) {
	l.scanMu.Lock()
	defer l.scanMu.Unlock()
	if scope == "" || scope == "@downloads" {
		l.refreshDownloads(ctx)
	}
	settings := l.Settings()
	for _, dir := range settings.Directories {
		if scope != "" && scope != dir.Path {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		pictures, err := scanMedia(ctx, dir.Path)
		if err != nil {
			l.mu.Lock()
			l.directoryErrors[dir.Path] = err
			l.mu.Unlock()
			l.notify()
			continue
		}
		// 两次状态检查之间留出写入时间，复制中的文件保持旧索引并稍后重试。
		timer := time.NewTimer(500 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		l.mu.Lock()
		previous := make(map[string]libraryEntry)
		for _, entry := range l.entries[dir.Path] {
			previous[entry.Path] = entry
		}
		l.mu.Unlock()
		entries := make([]libraryEntry, 0, len(pictures))
		for _, p := range pictures {
			canonical, pathErr := canonicalLibraryPath(p.path)
			if pathErr != nil {
				continue
			}
			p.path = canonical
			info, statErr := os.Stat(p.path)
			if statErr != nil {
				if old, exists := previous[p.path]; exists && !errors.Is(statErr, os.ErrNotExist) {
					entries = append(entries, old)
				}
				continue
			}
			old, existed := previous[p.path]
			size, modified := info.Size(), info.ModTime().UnixNano()
			if p.size == size && p.modified == modified {
				if existed && old.Size == size && old.Modified == modified && old.Video == p.isVideo {
					entries = append(entries, old)
					continue
				}
				if readableLibraryMedia(p.path, p.isVideo) {
					entry, err := hashLibraryEntry(ctx, p.path, p.isVideo)
					if err == nil && entry.Size == size && entry.Modified == modified {
						entries = append(entries, entry)
						continue
					}
				}
			}
			if existed {
				entries = append(entries, old)
			}
		}
		l.persistMu.Lock()
		l.mu.Lock()
		registered := false
		for _, current := range l.settings.Directories {
			if current.Path == dir.Path {
				registered = true
			}
		}
		hadError := l.directoryErrors[dir.Path] != nil
		delete(l.directoryErrors, dir.Path)
		changed := registered && !reflect.DeepEqual(l.entries[dir.Path], entries)
		if changed && ctx.Err() == nil {
			old := l.entries[dir.Path]
			l.entries[dir.Path] = entries
			l.lastError = l.saveIndex()
			if l.lastError != nil {
				l.entries[dir.Path] = old
			}
		}
		l.mu.Unlock()
		l.persistMu.Unlock()
		if changed || hadError {
			l.notify()
		}
	}
}

func readableLibraryMedia(path string, video bool) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	if !video {
		_, _, err = image.DecodeConfig(file)
		return err == nil
	}
	header := make([]byte, 12)
	_, err = io.ReadFull(file, header)
	return err == nil && string(header[4:8]) == "ftyp"
}
