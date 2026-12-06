package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type FavoriteRecord struct {
	Item      OnlineItem `json:"item"`
	AddedAt   time.Time  `json:"added_at"`
	LocalPath string     `json:"local_path,omitempty"`
}
type FavoritesStore struct {
	mu        sync.Mutex
	persistMu sync.Mutex
	path      string
	records   map[string]FavoriteRecord
}

func NewFavoritesStore(path string) (*FavoritesStore, error) {
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(dir, "Deskitty", "favorites.json")
	}
	s := &FavoritesStore{path: path, records: make(map[string]FavoriteRecord)}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s.records)
	if s.records == nil {
		s.records = make(map[string]FavoriteRecord)
	}
	return s, err
}
func (s *FavoritesStore) Contains(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.records[id]
	return ok
}
func (s *FavoritesStore) List(kind int) []OnlineItem {
	s.mu.Lock()
	var records []FavoriteRecord
	for _, r := range s.records {
		if r.Item.Type == kind {
			records = append(records, r)
		}
	}
	s.mu.Unlock()
	sort.Slice(records, func(i, j int) bool { return records[i].AddedAt.After(records[j].AddedAt) })
	items := make([]OnlineItem, 0, len(records))
	for _, r := range records {
		r.Item.localPath = r.LocalPath
		items = append(items, r.Item)
	}
	return items
}
func (s *FavoritesStore) Set(item OnlineItem, favorite bool) error {
	s.persistMu.Lock()
	defer s.persistMu.Unlock()
	s.mu.Lock()
	next := make(map[string]FavoriteRecord, len(s.records))
	for id, r := range s.records {
		next[id] = r
	}
	s.mu.Unlock()
	if favorite {
		if _, ok := next[item.ID]; !ok {
			next[item.ID] = FavoriteRecord{Item: item, AddedAt: time.Now(), LocalPath: item.localPath}
		}
	} else {
		delete(next, item.ID)
	}
	b, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".favorites-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err = tmp.Write(b); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), s.path); err != nil {
		return err
	}
	s.mu.Lock()
	s.records = next
	s.mu.Unlock()
	return nil
}
