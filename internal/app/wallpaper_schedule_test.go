package app

import (
	"os"
	"path/filepath"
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

func TestTrayRotationUsesConfiguredSources(t *testing.T) {
	for _, interval := range []string{"5m", "startup"} {
		prefs := wallpaperPreferences{Interval: interval, Source: sourceOnline, Favorites: true}
		if got := prefs.rotationSources(true); got != prefs {
			t.Fatalf("tray rotation changed %s preferences: %+v", interval, got)
		}
	}
}

func TestTrayRotationUsesAllSourcesWhenScheduleIsOff(t *testing.T) {
	prefs := wallpaperPreferences{Source: sourceLocal, Static: true, Favorites: true}
	got := prefs.rotationSources(true)
	if got != (wallpaperPreferences{Source: sourceAll, Dynamic: true, Static: true}) {
		t.Fatalf("unexpected one-time rotation sources: %+v", got)
	}
}

func TestWallpaperHistorySkipsMissing(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.jpg")
	if err := os.WriteFile(valid, []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, step := range []int{-1, 1} {
		h := wallpaperHistory{entries: []wallpaperEntry{
			{path: valid}, {path: dir}, {path: "current"}, {path: filepath.Join(dir, "missing")}, {path: valid},
		}, index: 2}
		h.skipMissing(step)
		if h.entries[h.index].path != "current" || h.entries[h.index+step].path != valid {
			t.Fatalf("wrong target for step %d: %+v", step, h)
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
func TestRotationSkipsActiveDownload(t *testing.T) {
	m := &DownloadManager{DownloadDir: t.TempDir()}
	item := OnlineItem{ID: "123", Type: 2}
	active := filepath.Join(m.folder(item, "full"), "sunset_123.jpg")
	key := "local:" + active
	items := []scheduledWallpaper{{key: key, path: active}, m.rotationCandidate(item, active), {key: "local:other"}}
	if items[1].key != key || scheduledCandidate(items, key).key != "local:other" {
		t.Fatal("active wallpaper can recur through the online source")
	}
}
