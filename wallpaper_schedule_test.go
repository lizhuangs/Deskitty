package main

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
	items := []OnlineItem{{ID: "a", Type: 1}, {ID: "a", Type: 1}, {ID: "b", Type: 2}}
	if got := scheduledCandidate(items, "a"); got.ID != "b" {
		t.Fatalf("selected %q instead of avoiding the current wallpaper", got.ID)
	}
	if got := scheduledCandidate(items[:2], "a"); got.ID != "a" {
		t.Fatalf("single candidate = %q", got.ID)
	}
	if got := scheduledCandidate(nil, ""); got.ID != "" {
		t.Fatalf("empty pool returned %q", got.ID)
	}
}
