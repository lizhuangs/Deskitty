package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestWorkspaceWideDiscoveryLayout(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab = 1
	g.cardSize.Value = 80
	feed := &g.feeds[g.tab]
	feed.loaded, feed.discovery.started = true, true
	for i := range 30 {
		item := OnlineItem{ID: fmt.Sprint(i + 1), Title: fmt.Sprintf("素材 %d", i+1), Type: 1}
		feed.items = append(feed.items, item)
	}
	feed.discovery.ranks[0] = feed.items[10:15]
	driver := workspaceTestDriver(t, g)
	if err := driver.Resize(1540, 1080); err != nil {
		t.Fatal(err)
	}
	paint := func() map[string]gfx.Rect {
		t.Helper()
		for range 3 {
			if err := driver.Paint(); err != nil {
				t.Fatal(err)
			}
		}
		bounds := map[string]gfx.Rect{}
		for _, hit := range driver.Snapshot().Hits {
			if !hit.IsLabel {
				bounds[hit.Label] = hit.Bounds
			}
		}
		return bounds
	}
	bounds := paint()
	for _, label := range []string{"动态壁纸", "静态壁纸", "本地目录", "壁纸搜索"} {
		b := bounds[label]
		if b.Width <= 0 || b.Y < 0 || b.Y+b.Height > windowTitlebarHeight {
			t.Fatalf("%s outside title bar: %v", label, b)
		}
	}
	hero, top, strip := bounds["预览 素材 1"], bounds["素材 11"], bounds["素材 12"]
	if hero.Width <= top.Width || top.X < hero.X+hero.Width || top.Width < 300 || top.Height < 3*strip.Height || top.Width != strip.Width || strip.Y < top.Y+top.Height {
		t.Fatalf("unexpected hero/rank geometry: hero=%v top=%v strip=%v", hero, top, strip)
	}
	checkRow := func(bounds map[string]gfx.Rect) {
		t.Helper()
		var edge float32
		for label, b := range bounds {
			if strings.HasPrefix(label, "预览 素材 ") {
				edge = max(edge, b.X+b.Width)
			}
		}
		right := float32(driver.Snapshot().Width - 32)
		if bar := bounds["素材列表滚动条"]; bar.Width > 0 {
			right = bar.X
		}
		if gap := right - edge; gap < 0 || gap > 10 {
			t.Fatalf("right edge %.1f, scrollbar %v", edge, bounds["素材列表滚动条"])
		}
	}
	checkRow(bounds)
	if err := driver.Move(strip.X+10, strip.Y+strip.Height/2); err != nil {
		t.Fatal(err)
	}
	hovered := paint()
	if hovered["素材 12"].Height != top.Height || hovered["素材 11"].Height != strip.Height {
		t.Fatal("hover did not transfer the expanded card")
	}
	feed.category = 5
	checkRow(paint())
	feed.discovery.fullRank = true
	checkRow(paint())
}

func TestWorkspaceBrowseDiscovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := "{}"
		switch r.URL.Path {
		case "/4697":
			data = `{"tree":[{"id":0,"children":[{"id":-1,"name":"发现"},{"id":-2,"name":"热榜"},{"id":5,"name":"治愈"}]}]}`
		case "/4891", "/4892":
			data = `{"items":[{"id":"rank","title":"榜单壁纸","type":1}]}`
		case "/4665":
			var body struct {
				Category int `json:"category_l1_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			data = fmt.Sprintf(`{"items":[{"id":"wall-%d","title":"分类 %d","type":1}]}`, body.Category, body.Category)
		}
		fmt.Fprintf(w, `{"code":0,"data":%s}`, data)
	}))
	t.Cleanup(server.Close)
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "动态壁纸", gfx.PointerButtonPrimary)
	f := &g.feeds[1]
	waitWorkspace(t, driver, func() bool { return f.loaded && f.discovery.pending == 0 })
	if hero := selectedHero(f); hero.ID != "wall-0" {
		t.Fatalf("unexpected fallback hero %+v", hero)
	}
	if f.discovery.rank != 1 {
		t.Fatal("expected rising rank by default")
	}
	clickGalleryControl(t, driver, "查看更多", gfx.PointerButtonPrimary)
	if !f.discovery.fullRank || f.discovery.rank != 1 || g.onlineItems(1)[0].ID != "rank" {
		t.Fatal("more did not open rising rank")
	}
	clickGalleryControl(t, driver, "返回列表", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "治愈", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return f.category == 5 && f.loaded && !f.loading })
	if f.hasMore || len(f.items) != 1 || f.items[0].ID != "wall-5" {
		t.Fatalf("unexpected category feed: %+v", f.items)
	}
}
