package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestDiscoveryDetailSwitchDuringPlayerCleanup(t *testing.T) {
	g := &gallery{}
	g.openDiscoveryDetail(OnlineItem{ID: "first"})
	task := newPreviewTask(nil)
	g.detailPage.playTask = task
	task.uiPost = func(fn func()) { fn() }
	task.loaded(func() {
		if g.detailPage == nil || g.detailPage.item.ID != "second" {
			t.Fatal("repaint during cleanup still sees the old page")
		}
		g.openDiscoveryDetail(OnlineItem{ID: "second"})
	})
	g.openDiscoveryDetail(OnlineItem{ID: "second"})
	if len(g.detailTrail) != 1 || g.detailTrail[0].ID != "first" {
		t.Fatalf("unexpected navigation history: %v", g.detailTrail)
	}
}

func TestDiscoveryDetailNewPageStartsAtTop(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab = 1
	g.openDiscoveryDetail(OnlineItem{ID: "first", Title: "First", Type: 2})
	items := make([]OnlineItem, 40)
	for i := range items {
		items[i] = OnlineItem{ID: fmt.Sprint(i + 1), Title: fmt.Sprintf("Related %d", i+1), Type: 2}
	}
	g.detailPage.similar = items
	g.detailPage.hot = items[:3]
	driver := workspaceTestDriver(t, g)
	buttonY := func() float32 {
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == desktopPreviewLabel && !hit.IsLabel {
				return hit.Bounds.Y
			}
		}
		return -1
	}
	initialY := buttonY()
	if initialY <= 0 {
		t.Fatal("desktop preview button is not visible at page start")
	}
	if err := driver.Scroll(gfx.ScrollEvent{X: 200, Y: 300, DeltaY: 1200, Precise: true}); err != nil {
		t.Fatal(err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if buttonY() == initialY {
		t.Fatal("fixture did not scroll")
	}
	clickGalleryControl(t, driver, "回到顶部", gfx.PointerButtonPrimary)
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if y := buttonY(); y != initialY {
		t.Fatalf("scroll-to-top button ended at y=%v, want %v", y, initialY)
	}
	if err := driver.Scroll(gfx.ScrollEvent{X: 200, Y: 300, DeltaY: 1200, Precise: true}); err != nil {
		t.Fatal(err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	g.openDiscoveryDetail(items[10])
	g.detailPage.similar = items
	g.detailPage.hot = items[:3]
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if y := buttonY(); y != initialY {
		t.Fatalf("new detail button at y=%v, want %v", y, initialY)
	}
}

func TestDiscoveryDetailOpensRelatedAndReturns(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ID string `json:"content_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		var data any
		switch r.URL.Path {
		case "/4668":
			data = map[string]any{"detail": OnlineItem{ID: request.ID, Title: "Detail " + request.ID, Type: 1}}
		case "/4669":
			data = map[string]any{"hot_in_category": []OnlineItem{{ID: "b", Title: "Hot", Type: 1}}, "similar_by_tags": []OnlineItem{{ID: "c", Title: "Similar", Type: 1}}}
		default:
			data = map[string]any{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": data})
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	g.tab = 1
	g.feeds[1].loaded = true
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	waitPage := func(id string) {
		t.Helper()
		waitWorkspace(t, driver, func() bool {
			p := g.detailPage
			return p != nil && p.item.Title == "Detail "+id && len(p.hot) == 1 && len(p.similar) == 1
		})
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
	}
	g.openDiscoveryDetail(OnlineItem{ID: "a", Title: "Card a", Type: 1})
	waitPage("a")
	clickGalleryControl(t, driver, "预览 Hot", gfx.PointerButtonPrimary)
	waitPage("b")
	clickGalleryControl(t, driver, "返回", gfx.PointerButtonPrimary)
	waitPage("a")
	clickGalleryControl(t, driver, "返回", gfx.PointerButtonPrimary)
	if g.detailPage != nil || len(g.detailTrail) != 0 {
		t.Fatal("return did not restore the feed")
	}
}

func TestDiscoveryDetailIgnoresCancelledPage(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID string `json:"content_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.ID == "old" && r.URL.Path == "/4669" {
			close(started)
			<-r.Context().Done()
			close(finished)
			return
		}
		if r.URL.Path == "/4668" {
			http.Error(w, "offline", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{
			"similar_by_tags": []OnlineItem{{ID: "related-" + body.ID, Type: 1}},
		}})
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	g.tab = 1
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	g.openDiscoveryDetail(OnlineItem{ID: "old", Title: "Old", Type: 1})
	defer g.leaveDiscoveryDetails()
	driver := workspaceTestDriver(t, g)
	waitWorkspace(t, driver, func() bool {
		select {
		case <-started:
			return true
		default:
			return false
		}
	})
	g.openDiscoveryDetail(OnlineItem{ID: "current", Title: "Fallback", Type: 1})
	waitWorkspace(t, driver, func() bool {
		p := g.detailPage
		return p.detailError != "" && !p.loadingRelated
	})
	waitWorkspace(t, driver, func() bool {
		select {
		case <-finished:
			return true
		default:
			return false
		}
	})
	p := g.detailPage
	if p.item.Title != "Fallback" || len(p.similar) != 1 || p.similar[0].ID != "related-current" {
		t.Fatalf("unexpected detail after cancellation: %+v", p)
	}
}
