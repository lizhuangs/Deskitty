package app

import (
	"math"
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestWindowThemePresets(t *testing.T) {
	if windowTheme("").palette() != windowTheme("light").palette() || windowTheme("unknown").palette() != windowTheme("light").palette() {
		t.Fatal("missing and unknown themes should fall back to light")
	}
	if p := windowTheme("dark").palette(); p.Background.Green >= p.Foreground.Green {
		t.Fatal("dark preset should use a dark background")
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
		{"blueprint", "轨道夜航"}, {"taxicab", "雾面钛银"}, {"cabaret", "碳纤维"},
		{"signal", "电子墨水"}, {"terminal", "磷光终端"}, {"ultraviolet", "紫电霓虹"},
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

func themeContrast(a, b gfx.Color) float64 {
	linear := func(value float32) float64 {
		v := float64(value)
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	luminance := func(c gfx.Color) float64 { return .2126*linear(c.Red) + .7152*linear(c.Green) + .0722*linear(c.Blue) }
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func TestWindowThemeContrast(t *testing.T) {
	for _, theme := range windowThemes {
		p := theme.palette()
		for name, pair := range map[string][2]gfx.Color{
			"page": {p.Foreground, p.Background}, "card": {p.CardForeground, p.Card},
			"popover": {p.PopoverForeground, p.Popover}, "primary": {p.PrimaryForeground, p.Primary},
			"secondary": {p.SecondaryForeground, p.Secondary}, "selected": {p.SelectionForeground, p.Selection},
			"label": {p.MutedForeground, p.Background}, "hint": {p.MutedForeground, p.Card},
			"placeholder": {p.MutedForeground, p.Muted}, "hover": {p.Foreground, p.Hover},
			"link": {p.Primary, p.Card}, "accent": {p.AccentForeground, p.Accent},
			"navigation": {workspaceAccent(&p), p.Background.Mix(workspaceAccent(&p), .14)},
		} {
			if ratio := themeContrast(pair[0], pair[1]); ratio < 4.5 {
				t.Errorf("%s %s contrast %.2f", theme, name, ratio)
			}
		}
	}
}
