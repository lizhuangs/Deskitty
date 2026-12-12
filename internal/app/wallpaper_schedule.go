package app

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type wallpaperPreferences struct {
	KeepPlayingWhenCovered bool            `json:"keep_playing_when_covered,omitempty"`
	Interval               string          `json:"interval"`
	Source                 wallpaperSource `json:"source,omitempty"`
	Dynamic                bool            `json:"dynamic"`
	Static                 bool            `json:"static"`
	Favorites              bool            `json:"favorites"`
	Autostart              bool            `json:"autostart"`
	Launch                 string          `json:"launch"`
	DiagnosticsDisabled    bool            `json:"memory_diagnostics_disabled,omitempty"`
}

type wallpaperSource string

const (
	sourceOnline wallpaperSource = ""
	sourceLocal  wallpaperSource = "local"
	sourceAll    wallpaperSource = "all"
)

func (p wallpaperPreferences) includesOnline() bool { return p.Source != sourceLocal }

func (p wallpaperPreferences) localCandidates(pictures []picture) []scheduledWallpaper {
	var items []scheduledWallpaper
	if p.Source == sourceOnline {
		return items
	}
	for _, picture := range pictures {
		if (picture.isVideo && p.Dynamic) || (!picture.isVideo && p.Static) {
			items = append(items, scheduledWallpaper{key: "local:" + picture.path, path: picture.path, dynamic: picture.isVideo})
		}
	}
	return items
}

var scheduleIntervals = []struct {
	id, label string
	delay     time.Duration
}{
	{"", "不启用", 0}, {"startup", "每次启动", 0},
	{"1m", "1 分钟", time.Minute}, {"5m", "5 分钟", 5 * time.Minute},
	{"10m", "10 分钟", 10 * time.Minute}, {"20m", "20 分钟", 20 * time.Minute},
	{"30m", "30 分钟", 30 * time.Minute}, {"1h", "1 小时", time.Hour},
	{"6h", "6 小时", 6 * time.Hour}, {"12h", "12 小时", 12 * time.Hour},
	{"24h", "1 天", 24 * time.Hour},
}

func (p wallpaperPreferences) delay() time.Duration {
	for _, option := range scheduleIntervals {
		if option.id == p.Interval {
			return option.delay
		}
	}
	return 0
}

func (p wallpaperPreferences) validate() error {
	if p.Interval != "" && p.Interval != "startup" && p.delay() == 0 {
		return errors.New(tr("未知的切换频率"))
	}
	switch p.Source {
	case sourceOnline, sourceLocal, sourceAll:
	default:
		return errors.New(tr("未知的壁纸来源"))
	}
	if p.Interval != "" && !p.Dynamic && !p.Static && !(p.includesOnline() && p.Favorites) {
		return errors.New(tr("请至少选择一种壁纸类型"))
	}
	return nil
}

type scheduledWallpaper struct {
	key, path string
	dynamic   bool
	online    OnlineItem
}

func scheduledCandidate(items []scheduledWallpaper, previous string) scheduledWallpaper {
	seen := make(map[string]bool)
	var choices []scheduledWallpaper
	var fallback scheduledWallpaper
	for _, item := range items {
		if item.key == "" || seen[item.key] {
			continue
		}
		seen[item.key] = true
		if item.key == previous {
			fallback = item
		} else {
			choices = append(choices, item)
		}
	}
	if len(choices) == 0 {
		return fallback
	}
	return choices[rand.IntN(len(choices))]
}

type wallpaperSchedule struct {
	preferences wallpaperPreferences
	stopTimer   func()
	cancel      context.CancelFunc
	generation  uint64
	busy        bool
}

func (s *wallpaperSchedule) stop() {
	s.generation++
	if s.stopTimer != nil {
		s.stopTimer()
		s.stopTimer = nil
	}
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.busy = false
}

func (s *wallpaperSchedule) start(g *gallery, startup bool) {
	s.stop()
	if s.preferences.validate() != nil {
		return
	}
	if s.preferences.Interval == "startup" && startup {
		s.rotate(g, false)
	}
	s.arm(g)
}

func (s *wallpaperSchedule) arm(g *gallery) {
	if delay := s.preferences.delay(); delay > 0 {
		generation := s.generation
		s.stopTimer = g.application.PostAfter(delay, func() {
			if generation != s.generation || g.stopped {
				return
			}
			s.rotate(g, false)
			s.arm(g)
		})
	}
}

func (s *wallpaperSchedule) switchNow(g *gallery) {
	if g.stopped || g.applying {
		return
	}
	s.stop()
	g.intent++
	s.rotate(g, true)
}

type wallpaperEntry struct {
	path  string
	video bool
}

type wallpaperHistory struct {
	entries []wallpaperEntry
	index   int
}

func (h *wallpaperHistory) canMove(step int) bool {
	i := h.index + step
	return i >= 0 && i < len(h.entries)
}

func (h *wallpaperHistory) applied(req wallpaperRequest) {
	if req.historyStep != 0 {
		h.index += req.historyStep
		return
	}
	entry := wallpaperEntry{req.path, req.video}
	if len(h.entries) > 0 {
		if h.entries[h.index] == entry {
			return
		}
		h.entries = h.entries[:h.index+1]
	}
	const limit = 100
	if len(h.entries) == limit {
		copy(h.entries, h.entries[1:])
		h.entries = h.entries[:limit-1]
	}
	h.entries = append(h.entries, entry)
	h.index = len(h.entries) - 1
}

func (h *wallpaperHistory) skipMissing(step int) {
	for h.canMove(step) {
		i := h.index + step
		info, err := os.Stat(h.entries[i].path)
		if err == nil && info.Mode().IsRegular() || err != nil && !errors.Is(err, os.ErrNotExist) {
			return
		}
		h.entries = slices.Delete(h.entries, i, i+1)
		if step < 0 {
			h.index--
		}
	}
}

func (s *wallpaperSchedule) navigate(g *gallery, step int) {
	if g.stopped || g.applying {
		return
	}
	if !g.history.canMove(step) {
		if step > 0 {
			s.switchNow(g)
		}
		return
	}
	s.stop()
	g.intent++
	generation, intent := s.generation, g.intent
	history := g.history
	history.entries = slices.Clone(history.entries)
	// 历史可能指向网络盘，避免文件检查阻塞托盘。
	go func() {
		history.skipMissing(step)
		g.post(func() {
			if generation != s.generation {
				return
			}
			if intent != g.intent || g.applying {
				s.arm(g)
				return
			}
			g.history = history
			if history.canMove(step) {
				s.applyHistory(g, step)
			} else if step > 0 {
				s.rotate(g, true)
			} else {
				s.arm(g)
			}
		})
	}()
}

func (s *wallpaperSchedule) applyHistory(g *gallery, step int) {
	entry := g.history.entries[g.history.index+step]
	generation := s.generation
	g.applyWallpaperRequest(wallpaperRequest{
		path: entry.path, video: entry.video, token: g.intent, historyStep: step,
		onDone: func(error) {
			if generation == s.generation && !g.stopped {
				s.arm(g)
			}
		},
	})
}

func (p wallpaperPreferences) rotationSources(manual bool) wallpaperPreferences {
	if manual && p.Interval == "" {
		return wallpaperPreferences{Source: sourceAll, Dynamic: true, Static: true}
	}
	return p
}

func (m *DownloadManager) rotationCandidate(item OnlineItem, active string) scheduledWallpaper {
	key := "online:" + item.ID
	if active != "" && filepath.Dir(active) == m.folder(item, "full") {
		stem := strings.TrimSuffix(filepath.Base(active), filepath.Ext(active))
		if matchesDownloadStem(stem, item.ID, fullFileKey(item)) {
			key = "local:" + active
		}
	}
	return scheduledWallpaper{key: key, online: item, dynamic: item.Type == 1}
}

func (s *wallpaperSchedule) rotate(g *gallery, manual bool) {
	if s.busy || g.applying || (!manual && g.desktopInactive()) {
		return
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	s.cancel, s.busy = cancel, true
	prefs, generation, intent := s.preferences.rotationSources(manual), s.generation, g.intent
	active, client, downloads, library := g.active, g.client, g.downloads, g.library
	previous := "local:" + active
	var items []OnlineItem
	if prefs.includesOnline() && prefs.Favorites && g.favorites != nil {
		if prefs.Dynamic || !prefs.Static {
			items = g.favorites.List(1)
		}
		if prefs.Static || !prefs.Dynamic {
			items = append(items, g.favorites.List(2)...)
		}
	}
	go func() {
		defer cancel()
		var local []scheduledWallpaper
		if prefs.Source != sourceOnline && library != nil {
			local = prefs.localCandidates(library.Snapshot(""))
		}
		candidates := append([]scheduledWallpaper(nil), local...)
		var loadErr error
		for _, source := range []struct {
			enabled bool
			kind    int
		}{{prefs.Dynamic, 1}, {prefs.Static, 2}} {
			if prefs.includesOnline() && client != nil && downloads != nil && source.enabled && ctx.Err() == nil {
				page, err := client.List(ctx, source.kind, "")
				items = append(items, page.Items...)
				loadErr = errors.Join(loadErr, err)
			}
		}
		if downloads != nil {
			for _, item := range items {
				if item.ID != "" {
					candidates = append(candidates, downloads.rotationCandidate(item, active))
				}
			}
		}
		item := scheduledCandidate(candidates, previous)
		var err error
		if item.key == "" {
			err = errors.Join(errors.New("no wallpaper candidates"), loadErr)
		} else if item.path == "" {
			item.path, err = downloads.Fetch(ctx, item.online, "full", nil)
			if err == nil && library != nil && ctx.Err() == nil {
				err = library.RegisterFile(item.path)
			}
			if err != nil && len(local) != 0 && ctx.Err() == nil {
				item, err = scheduledCandidate(local, previous), nil
			}
		}
		g.application.Post(func() {
			if generation != s.generation || g.stopped {
				return
			}
			s.cancel, s.busy = nil, false
			finish := func(error) {
				if generation != s.generation || g.stopped {
					return
				}
				if manual {
					s.arm(g)
				}
			}
			if g.intent != intent || g.applying || (!manual && g.desktopInactive()) {
				finish(context.Canceled)
				return
			}
			if err != nil {
				finish(err)
				log.Printf("Rotate wallpaper: %v", err)
				g.status = tr("切换壁纸失败，请检查网络和壁纸来源。")
				if prefs.Source == sourceLocal {
					g.status = tr("本地目录没有符合所选类型的壁纸，已保留当前壁纸。")
				}
			} else {
				g.syncLocal()
				g.applyWallpaperRequest(wallpaperRequest{path: item.path, video: item.dynamic, token: intent, onDone: finish})
			}
			g.wake.Invalidate()
		})
	}()
}
