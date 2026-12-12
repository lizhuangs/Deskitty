package app

import (
	"testing"
	"time"
)

func TestWallpaperScheduleSettings(t *testing.T) {
	for _, item := range scheduleIntervals[2:] {
		s := wallpaperPreferences{Interval: item.id, Static: true}
		if err := s.validate(); err != nil || s.delay() < time.Minute {
			t.Fatalf("interval %q: %s, %v", item.id, s.delay(), err)
		}
	}
	if err := (wallpaperPreferences{Interval: "startup"}).validate(); err == nil {
		t.Fatal("startup rotation needs a source")
	}
	if err := (wallpaperPreferences{Interval: "invalid", Static: true}).validate(); err == nil {
		t.Fatal("unknown interval accepted")
	}
}

func TestScheduledWallpaperCandidates(t *testing.T) {
	items := []scheduledWallpaper{{key: "a"}, {key: "a"}, {key: "b", path: "local.jpg"}}
	if got := scheduledCandidate(items, "a"); got.path != "local.jpg" {
		t.Fatalf("selected %+v instead of the local alternative", got)
	}
	if got := scheduledCandidate(items[:2], "a"); got.key != "a" {
		t.Fatalf("single candidate = %q", got.key)
	}
	if got := scheduledCandidate(nil, ""); got.key != "" {
		t.Fatalf("empty pool returned %q", got.key)
	}
}

func TestWallpaperScheduleSources(t *testing.T) {
	for _, tt := range []struct {
		source        wallpaperSource
		local, online bool
	}{{"", false, true}, {sourceLocal, true, false}, {sourceAll, true, true}} {
		p := wallpaperPreferences{Source: tt.source, Interval: "startup", Static: true}
		items := p.localCandidates([]picture{{path: "video.mp4", isVideo: true}, {path: "photo.jpg"}})
		if p.includesOnline() != tt.online || (len(items) == 1) != tt.local || (tt.local && items[0].path != "photo.jpg") {
			t.Fatalf("source %q yielded local candidates %+v, online %t", tt.source, items, p.includesOnline())
		}
	}
	if err := (wallpaperPreferences{Source: sourceLocal, Interval: "startup", Favorites: true}).validate(); err == nil {
		t.Fatal("online favorites cannot satisfy local-only validation")
	}
}

func TestLocalRotationRounds(t *testing.T) {
	items := []scheduledWallpaper{{key: "a"}, {key: "b"}, {key: "a"}, {key: "c"}}
	var remaining map[string]bool
	var previous string
	for range 3 {
		seen := map[string]bool{}
		for range 3 {
			var next scheduledWallpaper
			next, remaining = localRoundCandidate(items, remaining, previous)
			if next.key == "" || seen[next.key] || next.key == previous {
				t.Fatalf("unexpected choice %q after %q, already played %v", next.key, previous, seen)
			}
			seen[next.key] = true
			previous = next.key
		}
	}
	next, rest := localRoundCandidate(items, map[string]bool{"b": true, "removed": true}, "a")
	if next.key != "b" || len(rest) != 0 {
		t.Fatalf("changed library yielded %q, remaining %v", next.key, rest)
	}
}

func TestTrayRotationUsesConfiguredSources(t *testing.T) {
	for _, interval := range []string{"5m", "startup"} {
		prefs := wallpaperPreferences{Interval: interval, Source: sourceOnline, Favorites: true}
		if got := prefs.rotationSources(true); got != prefs {
			t.Fatalf("tray rotation changed %s preferences: %+v", interval, got)
		}
	}
}

func TestTrayRotationWhenScheduleIsOff(t *testing.T) {
	for _, prefs := range []wallpaperPreferences{
		{Source: sourceLocal, Static: true},
		{Source: sourceLocal, Dynamic: true, Selection: &rotationSelection{Folders: true, Paths: []string{"folder"}}},
		{Source: sourceLocal, Static: true, Selection: &rotationSelection{Paths: []string{"photo.png"}}},
		{Source: sourceOnline, Favorites: true},
		{Source: sourceAll, Dynamic: true, Favorites: true},
	} {
		if got := prefs.rotationSources(true); got != prefs {
			t.Errorf("manual rotation changed %+v to %+v", prefs, got)
		}
	}
	for _, source := range []wallpaperSource{sourceLocal, sourceOnline, sourceAll} {
		prefs := wallpaperPreferences{Source: source}
		if got := prefs.rotationSources(true); got.Source != source || !got.Static || !got.Dynamic || got.Interval != "" {
			t.Errorf("unexpected defaults for %q: %+v", source, got)
		}
	}
}

func TestWallpaperHistoryNavigation(t *testing.T) {
	var h wallpaperHistory
	a := wallpaperRequest{path: "a.jpg"}
	b := wallpaperRequest{path: "b.mp4", video: true}
	h.applied(a)
	h.applied(a)
	if h.canMove(-1) {
		t.Fatal("duplicate wallpaper created history")
	}
	h.applied(b)
	h.applied(wallpaperRequest{historyStep: -1})
	if !h.canMove(1) || h.entries[h.index].path != a.path {
		t.Fatal("previous wallpaper or forward history missing")
	}
	h.applied(wallpaperRequest{historyStep: 1})
	if !h.entries[h.index].video {
		t.Fatal("video history lost")
	}
	h.applied(wallpaperRequest{historyStep: -1})
	h.applied(wallpaperRequest{path: "c.jpg"})
	if h.canMove(1) || len(h.entries) != 2 {
		t.Fatal("new wallpaper retained obsolete forward history")
	}
}
