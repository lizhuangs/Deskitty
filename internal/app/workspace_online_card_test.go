package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestHomeDislikeFeedback(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		category, scene, code int
		hero                  bool
	}{
		{"feed", 0, 1, 0, false},
		{"category", 2, 3, 0, false},
		{"hero", 0, 5, 0, true},
		{"rejected", 0, 1, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := workspaceTestGallery(t)
			driver := workspaceTestDriver(t, g)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					IDs           []string `json:"content_ids"`
					Action, Scene int
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || r.URL.Path != "/4682" || len(body.IDs) != 1 || body.IDs[0] != "42" || body.Action != 6 || body.Scene != tc.scene {
					t.Errorf("unexpected request %s %+v (%v)", r.URL.Path, body, err)
				}
				fmt.Fprintf(w, `{"code":%d}`, tc.code)
			}))
			defer server.Close()
			g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
			g.tab = 1
			f := &g.feeds[1]
			f.loaded, f.discovery.started, f.category = true, true, tc.category
			f.items = []OnlineItem{{ID: "42"}, {ID: "43"}}
			g.dislikeHomeItem("42", tc.hero)
			waitWorkspace(t, driver, func() bool { return !f.dislikesPending["42"] })
			if tc.code == 0 && (len(f.items) != 1 || f.items[0].ID != "43" || g.status != "已减少此类推荐") {
				t.Fatal("accepted dislike did not remove the selected item")
			}
			if tc.code != 0 && (len(f.items) != 2 || g.status != "操作失败，请稍后重试") {
				t.Fatal("failed dislike did not preserve the list")
			}
		})
	}
}

func TestOnlineCardHoverAndOpen(t *testing.T) {
	g := workspaceTestGallery(t)
	item := OnlineItem{ID: "42", Title: "乡间小楼", Type: 1}
	g.tab = 1
	g.feeds[1].loaded = true
	g.feeds[1].items = []OnlineItem{item}
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	g.downloads = NewDownloadManager(&OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}, t.TempDir(), t.TempDir())
	driver := workspaceTestDriver(t, g)
	bounds := func(label string) (gfx.Rect, bool) {
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == label && !hit.IsLabel {
				return hit.Bounds, true
			}
		}
		return gfx.Rect{}, false
	}
	card, ok := bounds("预览 " + item.Title)
	if !ok {
		t.Fatal("card missing")
	}
	label := "设为壁纸"
	if _, ok := bounds(label); ok {
		t.Fatal("apply visible before hover")
	}
	if err := driver.Move(card.X+6, card.Y+6); err != nil {
		t.Fatal(err)
	}
	button, ok := bounds(label)
	if !ok {
		t.Fatal("apply missing on hover")
	}
	if button.X <= card.X || button.Y <= card.Y || button.X+button.Width > card.X+card.Width || button.Y+button.Height > card.Y+card.Height {
		t.Fatalf("apply button %v outside cover %v", button, card)
	}
	if err := driver.Move(button.X+button.Width/2, button.Y+button.Height/2); err != nil {
		t.Fatal(err)
	}
	if _, ok := bounds(label); !ok {
		t.Fatal("apply disappeared under pointer")
	}
	clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
	if g.intent != 1 || g.detailPage != nil {
		t.Fatal("apply must start a wallpaper change without opening details")
	}
	waitWorkspace(t, driver, func() bool { return !g.downloadsState[item.ID].busy })
	card, ok = bounds("预览 " + item.Title)
	if !ok {
		t.Fatal("card missing after apply")
	}
	if err := driver.Move(card.X+6, card.Y+6); err != nil {
		t.Fatal(err)
	}
	if err := driver.ClickButton(card.X+6, card.Y+6, gfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if g.detailPage == nil || g.detailPage.item.ID != item.ID {
		t.Fatal("card did not open its detail")
	}
}
