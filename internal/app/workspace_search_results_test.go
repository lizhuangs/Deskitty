package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestSearchResultsPagingFiltersAndDetailReturn(t *testing.T) {
	var failNext atomic.Bool
	failNext.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/4671" {
			fmt.Fprint(w, `{"code":0,"data":{}}`)
			return
		}
		var req struct {
			Query, Cursor string
			Types         []int
			Only4K        bool `json:"only_4k"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		if req.Query != "森林" {
			t.Errorf("query %q", req.Query)
		}
		if failNext.Swap(false) {
			http.Error(w, "temporary", http.StatusServiceUnavailable)
			return
		}
		data := map[string]any{"total": 39, "has_more": false}
		if !req.Only4K {
			start := 1
			if req.Cursor == "second" {
				start = 20
			} else {
				data["has_more"], data["next_cursor"] = true, "second"
			}
			items := []OnlineItem{}
			for i := start; i < start+20; i++ {
				items = append(items, OnlineItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("Forest %d", i), Type: 2})
			}
			data["items"] = items
		} else {
			if len(req.Types) != 1 || req.Types[0] != 2 {
				t.Errorf("unexpected filter: %+v", req.Types)
			}
			data["total"] = 0
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": data})
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	g.gridPrefs.Normal = 2
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	g.startSearch("  森林  ")
	page := g.searchPage
	waitWorkspace(t, driver, func() bool { return !page.loading && page.err != "" })
	clickGalleryControl(t, driver, "重试", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return page.loaded && !page.loading })
	if len(page.items) != 20 || page.total != 39 || page.cursor != "second" {
		t.Fatalf("unexpected first page: count=%d total=%d cursor=%q", len(page.items), page.total, page.cursor)
	}
	page.list.ScrollToEnd()
	waitWorkspace(t, driver, func() bool {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		return len(page.items) == 39 && !page.loading
	})
	if page.hasMore {
		t.Fatal("expected last page")
	}
	// 保留已滚动的位置进入详情，并通过页面的返回按钮回到同一行。
	page.list.ScrollTo(8, ui.ListStart)
	for range 3 {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
	}
	first, _ := page.list.Visible()
	var card string
	for _, hit := range driver.Snapshot().Hits {
		if !hit.IsLabel && strings.HasPrefix(hit.Label, "预览 Forest ") && hit.Bounds.Y > 170 && hit.Bounds.Y < 460 {
			card = hit.Label
			break
		}
	}
	if first <= 0 || card == "" {
		t.Fatalf("scrolled row=%d card=%q", first, card)
	}
	clickGalleryControl(t, driver, card, gfx.PointerButtonPrimary)
	if g.detailPage == nil {
		t.Fatal("search card did not open details")
	}
	clickGalleryControl(t, driver, "返回", gfx.PointerButtonPrimary)
	for range 3 {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
	}
	if row, _ := page.list.Visible(); g.searchPage != page || row != first {
		t.Fatalf("returned to row %d, want %d", row, first)
	}
	clickGalleryControl(t, driver, "回到顶部", gfx.PointerButtonPrimary)
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if row, _ := page.list.Visible(); row != 0 {
		t.Fatalf("top row %d", row)
	}
	clickGalleryControl(t, driver, "静态", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.searchPage.kind == 2 && g.searchPage.loaded })
	clickGalleryControl(t, driver, "仅看 4K", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.searchPage.only4K && g.searchPage.loaded })
	if len(g.searchPage.items) != 0 || g.searchPage.total != 0 {
		t.Fatal("expected empty filtered page")
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range driver.Snapshot().Texts {
		if v.Value == "没有找到符合条件的壁纸" {
			found = true
		}
	}
	if !found {
		t.Fatal("empty search message missing")
	}
	clickGalleryControl(t, driver, "返回", gfx.PointerButtonPrimary)
	if g.searchPage != nil {
		t.Fatal("search page remained open")
	}
}

func TestNewSearchCancelsPreviousRequest(t *testing.T) {
	started, cancelled := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Query string }
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Query == "slow" {
			close(started)
			select {
			case <-r.Context().Done():
				close(cancelled)
			case <-time.After(3 * time.Second):
			}
			return
		}
		fmt.Fprint(w, `{"code":0,"data":{"total":1,"items":[{"id":"new","title":"New result","type":2}]}}`)
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	g.startSearch("slow")
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not start")
	}
	g.startSearch("current")
	waitWorkspace(t, driver, func() bool { return !g.searchPage.loading })
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("previous request still active")
	}
	if g.searchPage.err != "" || len(g.searchPage.items) != 1 || g.searchPage.items[0].ID != "new" {
		t.Fatal("previous query affected current results")
	}
}
