package main

import (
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
	state.geometry.Theme = "forest"
	if err := state.Save(); err != nil {
		t.Fatal(err)
	}
	restored, err := openWindowState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if restored.geometry.Theme != "forest" {
		t.Fatalf("restored theme = %q", restored.geometry.Theme)
	}
}
