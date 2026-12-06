package app

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestWindowThemePresets(t *testing.T) {
	if windowTheme("").palette() != gfx.LightTheme() || windowTheme("unknown").palette() != gfx.LightTheme() {
		t.Fatal("missing and unknown themes should fall back to light")
	}
	if windowTheme("dark").palette() != gfx.DarkTheme() {
		t.Fatal("dark preset should use the dark palette")
	}
	seen := map[gfx.Color]bool{}
	for _, preset := range []struct {
		id    windowTheme
		label string
	}{
		{"lavender", "薰衣草"}, {"sakura", "樱花"}, {"amber", "琥珀"},
		{"terracotta", "赤陶"}, {"graphite", "石墨"},
		{"aurora", "极光渐变"}, {"mint", "薄荷微风"}, {"linen", "亚麻"},
		{"plum", "青梅"}, {"berry", "莓果"}, {"porcelain", "青瓷"},
		{"blueprint", "工程蓝图"}, {"taxicab", "城市黄黑"}, {"cabaret", "红幕剧场"},
		{"signal", "救援橙"}, {"terminal", "磷光终端"}, {"ultraviolet", "紫电霓虹"},
	} {
		if !slices.Contains(windowThemes, preset.id) || preset.id.label() != preset.label {
			t.Errorf("preset %q should appear as %q", preset.id, preset.label)
		}
	}
	for _, preset := range windowThemes {
		palette := preset.palette()
		if seen[palette.Background] {
			t.Fatalf("preset %q reuses another background", preset)
		}
		seen[palette.Background] = true
	}
}

func TestWindowThemePersists(t *testing.T) {
	dir := t.TempDir()
	state, err := openWindowState(dir)
	if err != nil {
		t.Fatal(err)
	}
	state.geometry.Theme = "graphite"
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	restored, err := openWindowState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if restored.geometry.Theme != "graphite" {
		t.Fatalf("restored theme = %q", restored.geometry.Theme)
	}
}
