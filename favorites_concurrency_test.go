package main

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func TestFavoritesConcurrentWritesPreserveRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "favorites.json")
	s, err := NewFavoritesStore(path)
	if err != nil {
		t.Fatal(err)
	}
	var writers sync.WaitGroup
	for n := 0; n < 12; n++ {
		writers.Add(1)
		go func(id int) {
			defer writers.Done()
			if err := s.Set(OnlineItem{ID: fmt.Sprint(id), Type: 2}, true); err != nil {
				t.Error(err)
			}
		}(n)
	}
	for n := 0; n < 12; n++ {
		s.Contains(fmt.Sprint(n))
		s.List(2)
	}
	writers.Wait()
	restored, err := NewFavoritesStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.List(2)) != 12 || len(s.List(2)) != 12 {
		t.Fatal("concurrent writes lost favorite records")
	}
}

func TestDownloadPinIndependentOfDiskLock(t *testing.T) {
	m := NewDownloadManager(NewOnlineClient(), t.TempDir(), t.TempDir())
	// 模拟磁盘验证正在执行，内存 Pin 仍应立即完成。
	m.cacheMu.Lock()
	release := m.Pin("preview.png")
	m.mu.Lock()
	count := m.pins["preview.png"]
	m.mu.Unlock()
	release()
	m.cacheMu.Unlock()
	if count != 1 {
		t.Fatal("pin was not registered")
	}
}
