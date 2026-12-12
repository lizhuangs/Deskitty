package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"deskitty/internal/jsonfile"
)

type libraryEntry struct {
	Path     string `json:"path"`
	MD5      string `json:"-"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
	Video    bool   `json:"video"`
}

type localLibrary struct {
	mu              sync.Mutex
	scanMu          sync.Mutex
	persistMu       sync.Mutex
	settingsMu      sync.Mutex
	configDir       string
	settings        appSettings
	entries         map[string][]libraryEntry
	titles          map[string]libraryTitle
	onChange        func()
	lastError       error
	cancel          context.CancelFunc
	watchError      error
	directoryErrors map[string]error
	wake            chan struct{}
	ctx             context.Context
	refreshPending  map[string]bool
	refreshing      bool
}

func openLocalLibrary(configDir string, onChange func()) (*localLibrary, error) {
	if configDir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		configDir = filepath.Join(base, "Deskitty")
	}
	l := &localLibrary{configDir: configDir, onChange: onChange, entries: make(map[string][]libraryEntry), directoryErrors: make(map[string]error), wake: make(chan struct{}, 1), ctx: context.Background()}
	l.settings = appSettings{Version: 1, CardSize: 60}
	settingsErr := jsonfile.Read(filepath.Join(configDir, "settings.json"), &l.settings)
	if settingsErr != nil {
		l.settings = appSettings{Version: 1, CardSize: 60}
	}
	entries, err := loadLibraryIndex(configDir)
	if err != nil {
		return nil, err
	}
	l.entries = entries
	l.titles, err = loadLibraryTitles(configDir)
	if err != nil {
		return nil, err
	}
	l.lastError = settingsErr
	return l, nil
}

func (l *localLibrary) Settings() appSettings {
	l.mu.Lock()
	defer l.mu.Unlock()
	result := l.settings
	result.Directories = append([]libraryDirectory(nil), result.Directories...)
	return result
}

func (l *localLibrary) LastError() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	all := []error{l.lastError, l.watchError}
	for _, err := range l.directoryErrors {
		all = append(all, err)
	}
	return errors.Join(all...)
}
func (l *localLibrary) notify() {
	if l.onChange != nil {
		l.onChange()
	}
}
func (l *localLibrary) signal() {
	select {
	case l.wake <- struct{}{}:
	default:
	}
}
func (l *localLibrary) saveSettings() error {
	snapshot := l.settings
	snapshot.Directories = append([]libraryDirectory(nil), snapshot.Directories...)
	l.mu.Unlock()
	err := jsonfile.Write(filepath.Join(l.configDir, "settings.json"), snapshot)
	l.mu.Lock()
	return err
}
func (l *localLibrary) saveIndex() error {
	snapshot := make(map[string][]libraryEntry, len(l.entries))
	for owner, entries := range l.entries {
		snapshot[owner] = append([]libraryEntry(nil), entries...)
	}
	l.mu.Unlock()
	err := writeLibraryIndex(l.configDir, snapshot)
	l.mu.Lock()
	return err
}

// JSON 偏好和 SQLite 索引分别串行写入。切换语言等操作无需等待扫描或数据库事务。
func (l *localLibrary) UpdatePreferences(update func(*appSettings)) error {
	l.settingsMu.Lock()
	defer l.settingsMu.Unlock()
	l.mu.Lock()
	defer l.mu.Unlock()
	previous := l.settings
	l.settings.Directories = append([]libraryDirectory(nil), previous.Directories...)
	update(&l.settings)
	if err := l.saveSettings(); err != nil {
		l.settings = previous
		return err
	}
	return nil
}

func (l *localLibrary) SelectDirectory(path string) error {
	path, err := canonicalLibraryPath(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("selected path is not a directory")
	}
	l.settingsMu.Lock()
	l.mu.Lock()
	previous := l.settings
	l.settings.Directories = append([]libraryDirectory(nil), previous.Directories...)
	found := false
	for i := range l.settings.Directories {
		if l.settings.Directories[i].Path == path {
			l.settings.Directories[i].SelectedAt = time.Now()
			found = true
		}
	}
	if !found {
		l.settings.Directories = append(l.settings.Directories, libraryDirectory{Path: path, SelectedAt: time.Now()})
	}
	l.settings.LatestDirectory = path
	err = l.saveSettings()
	if err != nil {
		l.settings = previous
	}
	l.mu.Unlock()
	l.settingsMu.Unlock()
	if err == nil {
		l.signal()
		l.Refresh(path)
		l.notify()
	}
	return err
}

func (l *localLibrary) RemoveDirectory(path string) error {
	path, err := canonicalLibraryPath(path)
	if err != nil {
		return err
	}
	// 同时修改两种存储时先等索引写入，避免持有设置锁等待 SQLite。
	l.persistMu.Lock()
	l.settingsMu.Lock()
	l.mu.Lock()
	previous := l.settings
	dirs := make([]libraryDirectory, 0)
	for _, dir := range l.settings.Directories {
		if dir.Path != path {
			dirs = append(dirs, dir)
		}
	}
	l.settings.Directories = dirs
	if l.settings.LatestDirectory == path {
		l.settings.LatestDirectory = ""
		var latest time.Time
		for _, dir := range dirs {
			if dir.SelectedAt.After(latest) {
				latest = dir.SelectedAt
				l.settings.LatestDirectory = dir.Path
			}
		}
	}
	if l.settings.LocalScope == path {
		l.settings.LocalScope = ""
	}
	err = l.saveSettings()
	l.settingsMu.Unlock()
	if err != nil {
		l.settings = previous
	} else {
		delete(l.directoryErrors, path)
		delete(l.entries, path)
		err = l.saveIndex()
	}
	l.mu.Unlock()
	l.persistMu.Unlock()
	l.signal()
	l.notify()
	return err
}

func (l *localLibrary) Snapshot(scope string) []picture {
	return l.snapshotSelection(scope, nil)
}

// selected 为 nil 时包含整个范围，空集合则不包含任何文件。
func (l *localLibrary) snapshotSelection(scope string, selected map[string]bool) []picture {
	missing := l.pruneMissing(scope, selected)
	return l.indexedPictures(scope, selected, missing)
}

func (l *localLibrary) indexedPictures(scope string, selected, missing map[string]bool) []picture {
	l.mu.Lock()
	seen := make(map[string]bool)
	result := make([]picture, 0)
	for owner, entries := range l.entries {
		if scope == "@downloads" && owner != "" {
			continue
		}
		if scope != "" && scope != "@downloads" && owner != scope {
			continue
		}
		for _, entry := range entries {
			if (selected != nil && !selected[entry.Path]) || missing[entry.Path] || seen[entry.Path] {
				continue
			}
			seen[entry.Path] = true
			name := filepath.Base(entry.Path)
			if title, ok := l.titles[entry.Path]; ok && title.md5 == entry.MD5 {
				name = title.text
			}
			result = append(result, picture{path: entry.Path, name: name, size: entry.Size, modified: entry.Modified, isVideo: entry.Video})
		}
	}
	l.mu.Unlock()
	sort.Slice(result, func(i, j int) bool {
		if result[i].size == result[j].size {
			return result[i].path < result[j].path
		}
		return result[i].size > result[j].size
	})
	return result
}

func (l *localLibrary) RegisterFile(path string) error {
	return l.registerOnlineFile(path, OnlineItem{})
}

func (l *localLibrary) registerOnlineFile(path string, item OnlineItem) error {
	l.persistMu.Lock()
	defer l.persistMu.Unlock()
	path, err := canonicalLibraryPath(path)
	if err != nil {
		return err
	}
	l.mu.Lock()
	ctx := l.ctx
	l.mu.Unlock()
	entry, err := hashLibraryEntry(ctx, path, filepath.Ext(path) == ".mp4")
	if err != nil {
		return err
	}
	l.mu.Lock()
	previous := append([]libraryEntry(nil), l.entries[""]...)
	found := false
	for i, old := range l.entries[""] {
		if old.Path == path {
			l.entries[""][i] = entry
			found = true
		}
	}
	if !found {
		l.entries[""] = append(l.entries[""], entry)
	}
	err = l.saveIndex()
	if err != nil {
		l.entries[""] = previous
	} else if item.ID != "" && item.Title != "" {
		l.mu.Unlock()
		err = storeLibraryTitle(l.configDir, entry, item)
		l.mu.Lock()
		if err == nil {
			l.titles[path] = libraryTitle{md5: entry.MD5, text: item.Title, contentID: item.ID}
		}
	}
	l.mu.Unlock()
	l.notify()
	return err
}

// ForgetFile 只同步已成功删除的文件，不触碰磁盘内容。
func (l *localLibrary) ForgetFile(path string) error {
	path, err := canonicalLibraryPath(path)
	if err != nil {
		return err
	}
	l.scanMu.Lock()
	defer l.scanMu.Unlock()
	l.persistMu.Lock()
	defer l.persistMu.Unlock()
	l.mu.Lock()
	err = l.removeIndexedPathsLocked(map[string]bool{path: true})
	l.mu.Unlock()
	l.notify()
	return err
}

// 调用方持有 persistMu 和 mu。删除路径后，SQLite 事务同时清理无引用的媒体记录。
func (l *localLibrary) removeIndexedPathsLocked(paths map[string]bool) error {
	previous := l.entries
	l.entries = make(map[string][]libraryEntry, len(previous))
	for owner, entries := range previous {
		kept := make([]libraryEntry, 0, len(entries))
		for _, entry := range entries {
			if !paths[entry.Path] {
				kept = append(kept, entry)
			}
		}
		l.entries[owner] = kept
	}
	err := l.saveIndex()
	if err != nil {
		l.entries = previous
	}
	return err
}

func (l *localLibrary) Start(parent context.Context) {
	l.mu.Lock()
	if l.cancel != nil {
		l.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	l.ctx = ctx
	l.cancel = cancel
	l.mu.Unlock()
	go l.watch(ctx)
}

func (l *localLibrary) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cancel != nil {
		l.cancel()
	}
}

func (l *localLibrary) ConfigDir() string { return l.configDir }
