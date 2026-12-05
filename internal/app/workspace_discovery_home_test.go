package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vivaui/viva/gfx"
)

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
	clickGalleryControl(t, driver, "新品飙升", gfx.PointerButtonPrimary)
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
