package app

import (
	"context"
	"testing"
	"time"
)

func TestDesktopPreviewDiscardsWindowsAfterReentrantCancel(t *testing.T) {
	old := &desktopPreviewTrial{cancel: func() {}}
	next := &desktopPreviewTrial{cancel: func() {}}
	g := &gallery{desktopTrial: old}
	g.cancelDesktopPreview()
	g.desktopTrial = next
	closed := 0
	for _, slot := range []*func(){&old.closeLayer, &old.closeControl} {
		if g.adoptTrialWindow(old, slot, func() { closed++ }) || *slot != nil {
			t.Fatal("obsolete window was retained")
		}
	}
	if !g.adoptTrialWindow(next, &next.closeLayer, func() { closed++ }) || closed != 2 {
		t.Fatal("obsolete windows must close without disturbing the replacement")
	}
	g.cancelDesktopPreview()
	if closed != 3 {
		t.Fatal("replacement must close once")
	}
}

func TestDesktopPreviewEndsOnceAndKeepsOriginalWallpaper(t *testing.T) {
	for _, confirm := range []bool{true, false} {
		ctx, cancel := context.WithCancel(context.Background())
		closed, restored, applied := 0, 0, 0
		trial := &desktopPreviewTrial{
			cancel: cancel, closeControl: func() { closed++ }, closeLayer: func() { closed++ },
			restore: func() error { restored++; return nil },
		}
		g := &gallery{desktopTrial: trial, active: "original"}
		set := func() { applied++ }
		if confirm {
			g.finishDesktopTrial(trial, set)
		} else {
			g.finishDesktopTrial(trial, nil)
		}
		g.finishDesktopTrial(trial, set)
		if closed != 2 || restored != 1 || ctx.Err() == nil || applied > 1 || (applied == 1) != confirm || g.active != "original" {
			t.Fatalf("confirm=%v closed=%d restored=%d applied=%d active=%q", confirm, closed, restored, applied, g.active)
		}
	}
}

func TestDesktopPreviewCountdown(t *testing.T) {
	start := time.Now()
	for _, tc := range []struct {
		elapsed time.Duration
		want    int
	}{{0, 10}, {time.Millisecond, 10}, {time.Second, 9}, {9999 * time.Millisecond, 1}, {10 * time.Second, 0}, {11 * time.Second, 0}} {
		if got := desktopPreviewSeconds(start.Add(desktopPreviewDuration), start.Add(tc.elapsed)); got != tc.want {
			t.Errorf("at %v: got %d want %d", tc.elapsed, got, tc.want)
		}
	}
}
