package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestWorkspaceRecommendationBatches(t *testing.T) {
	var batches atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/4665" {
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{}})
			return
		}
		batch := batches.Add(1)
		page := OnlinePage{}
		for i := 0; i < 24; i++ {
			id := fmt.Sprint(int(batch)*24 + i)
			page.Items = append(page.Items, OnlineItem{ID: id, Title: "sample " + id})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": page})
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "静态壁纸", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.feeds[2].loaded && !g.feeds[2].loading })
	for _, count := range []int{48, 72} {
		// 固定本批末行。ScrollToEnd 在多帧布局期间会继续追踪新增的末行。
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		list := &g.feeds[2].lists[0]
		list.ScrollTo(g.gridPositions[list].layout.rows-1, ui.ListEnd)
		waitWorkspace(t, driver, func() bool {
			if err := driver.Paint(); err != nil {
				t.Fatal(err)
			}
			return len(g.feeds[2].items) >= count && !g.feeds[2].loading
		})
	}
	if batches.Load() != 3 || !g.feeds[2].hasMore {
		t.Fatalf("batches=%d hasMore=%v", batches.Load(), g.feeds[2].hasMore)
	}
}
