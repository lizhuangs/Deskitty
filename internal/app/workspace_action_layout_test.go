package app

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestLocalizedCardActionLayout(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, locale := range []string{"zh-Hans", "zh-Hant", "en", "ja", "ko"} {
		setLanguage(locale)
		for _, tc := range []struct {
			name           string
			width, height  float32
			rank, expanded bool
		}{
			{"grid", 140, 0, false, false},
			{"hero", 540, 0, false, false},
			{"leader", 280, 158, true, true},
			{"narrow leader", 225, 126, true, true},
			{"strip", 225, 25, true, false},
		} {
			t.Run(locale+"/"+tc.name, func(t *testing.T) {
				g := workspaceTestGallery(t)
				item := OnlineItem{ID: "card", Title: "A long wallpaper title that fills the card and leaves room for action labels"}
				cardLabel := tr("预览 ") + item.Title
				if tc.rank {
					cardLabel = item.Title
				}
				page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
					ui.Column(c).Fill().Pad(12).Children(func() {
						if tc.rank {
							g.rankCoverCard(c, item, 1, tc.width, tc.height, tc.expanded)
						} else {
							g.onlineCardIn(c, item, tc.width, "home-"+tc.name)
						}
					})
				}})
				driver, err := app.NewDriver(ui.Configure(page, app.Config{Width: 700, Height: 400, Invalidator: &g.wake}), nil)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(driver.Close)
				box := func(label string) gfx.Rect {
					t.Helper()
					for _, hit := range driver.Snapshot().Hits {
						if hit.Label == label && !hit.IsLabel {
							return hit.Bounds
						}
					}
					t.Fatalf("missing control %q", label)
					return gfx.Rect{}
				}
				card := box(cardLabel)
				if err := driver.Move(card.X+card.Width/2, card.Y+card.Height/2); err != nil {
					t.Fatal(err)
				}
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				labels := []string{tr(desktopPreviewLabel)}
				if !tc.rank || tc.expanded {
					labels = append(labels, tr("设为壁纸"))
				}
				snapshot := driver.Snapshot()
				for _, label := range labels {
					button := box(label)
					if button.X < card.X || button.Y < card.Y || button.X+button.Width > card.X+card.Width+0.1 || button.Y+button.Height > card.Y+card.Height+0.1 {
						t.Fatalf("%q outside card: button=%+v card=%+v", label, button, card)
					}
					if button.Width == 30 {
						if tc.name == "hero" || tc.name == "leader" {
							t.Fatalf("wide card should display %q in full", label)
						}
						continue
					}
					found := false
					for i, text := range snapshot.Texts {
						if text.Value != label {
							continue
						}
						found = true
						right := text.Bounds.X + snapshot.TextWidths[i]
						if text.Bounds.X < button.X-0.1 || right > button.X+button.Width+0.1 || text.HasClip && snapshot.TextWidths[i] > text.ClipOf.Width+0.1 {
							t.Fatalf("%q does not fit: text=%+v measured=%.1f button=%+v", label, text, snapshot.TextWidths[i], button)
						}
					}
					if !found {
						t.Fatalf("button lost its full label %q", label)
					}
				}
			})
		}
	}
}
