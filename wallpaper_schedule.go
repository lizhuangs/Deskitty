package main

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"time"
)

type wallpaperPreferences struct {
	Interval  string `json:"interval"`
	Dynamic   bool   `json:"dynamic"`
	Static    bool   `json:"static"`
	Favorites bool   `json:"favorites"`
	Autostart bool   `json:"autostart"`
	Launch    string `json:"launch"`
}

var scheduleIntervals = []struct {
	id, label string
	delay     time.Duration
}{
	{"", "关闭", 0}, {"startup", "每次启动", 0},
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
		return errors.New("未知的切换频率")
	}
	if p.Interval != "" && !p.Dynamic && !p.Static && !p.Favorites {
		return errors.New("请至少选择一个壁纸来源")
	}
	return nil
}

func scheduledCandidate(items []OnlineItem, previous string) OnlineItem {
	seen := make(map[string]bool)
	var choices []OnlineItem
	var fallback OnlineItem
	for _, item := range items {
		if item.ID == "" || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		if item.ID == previous {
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
	last        string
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
		s.rotate(g)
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
			s.rotate(g)
			s.arm(g)
		})
	}
}

func (s *wallpaperSchedule) rotate(g *gallery) {
	if s.busy || g.applying || g.client == nil || g.downloads == nil {
		return
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	s.cancel, s.busy = cancel, true
	prefs, generation, intent := s.preferences, s.generation, g.intent
	previous, client, downloads, library := s.last, g.client, g.downloads, g.library
	var items []OnlineItem
	if prefs.Favorites && g.favorites != nil {
		items = append(g.favorites.List(1), g.favorites.List(2)...)
	}
	go func() {
		defer cancel()
		var loadErr error
		for _, source := range []struct {
			enabled bool
			kind    int
		}{{prefs.Dynamic, 1}, {prefs.Static, 2}} {
			if source.enabled && ctx.Err() == nil {
				page, err := client.List(ctx, source.kind, "")
				items = append(items, page.Items...)
				loadErr = errors.Join(loadErr, err)
			}
		}
		item := scheduledCandidate(items, previous)
		var path string
		var err error
		if item.ID == "" {
			err = errors.Join(errors.New("no wallpaper candidates"), loadErr)
		} else {
			path, err = downloads.Fetch(ctx, item, "full", nil)
			if err == nil && library != nil && ctx.Err() == nil {
				err = library.RegisterFile(path)
			}
		}
		g.application.Post(func() {
			if generation != s.generation || g.stopped {
				return
			}
			s.cancel, s.busy = nil, false
			if g.intent != intent || g.applying {
				return
			}
			if err != nil {
				log.Printf("Rotate wallpaper: %v", err)
				g.status = "自动切换壁纸失败，请检查网络和壁纸来源。"
			} else {
				s.last = item.ID
				g.syncLocal()
				g.requestSet(path, item.Type == 1, intent)
			}
			g.wake.Invalidate()
		})
	}()
}
