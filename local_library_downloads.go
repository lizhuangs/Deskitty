package main

import (
	"context"
	"errors"
	"os"
	"reflect"
)

// 独立下载条目不改变监听目录；仅启动或手动刷新时校验。
func (l *localLibrary) refreshDownloads(ctx context.Context) {
	l.persistMu.Lock()
	defer l.persistMu.Unlock()
	l.mu.Lock()
	previous := append([]libraryEntry(nil), l.entries[""]...)
	l.mu.Unlock()
	entries := make([]libraryEntry, 0, len(previous))
	for _, entry := range previous {
		if ctx.Err() != nil {
			return
		}
		info, err := os.Stat(entry.Path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err == nil && info.Mode().IsRegular() &&
			(entry.Size != info.Size() || entry.Modified != info.ModTime().UnixNano()) {
			if updated, err := hashLibraryEntry(ctx, entry.Path, entry.Video); err == nil {
				entry = updated
			}
		}
		// 权限或临时磁盘故障不会丢失已登记素材。
		entries = append(entries, entry)
	}
	if len(previous) == 0 || reflect.DeepEqual(previous, entries) {
		return
	}
	l.mu.Lock()
	l.entries[""] = entries
	l.lastError = l.saveIndex()
	if l.lastError != nil {
		l.entries[""] = previous
	}
	l.mu.Unlock()
	l.notify()
}
