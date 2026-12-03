package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func workspaceTestGallery(t *testing.T) *gallery {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	g := &gallery{cardSize: ui.SliderState{Value: 30}, previewImage: func(string) {}, previewVideo: func(string) {}}
	g.lifetime = ctx
	return g
}

func workspaceTestDriver(t *testing.T, g *gallery) *app.Driver {
	t.Helper()
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), app.Config{
		Width: 920, Height: 640, Invalidator: &g.wake,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	return driver
}

func waitWorkspace(t *testing.T, driver *app.Driver, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := driver.Pump(); err != nil {
			t.Fatal(err)
		}
		if ready() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("workspace operation did not finish")
}

func TestWorkspaceTabSwitching(t *testing.T) {
	g := workspaceTestGallery(t)
	g.feeds[1].loaded, g.feeds[2].loaded = true, true
	g.feeds[1].items = []OnlineItem{{ID: "1", Title: "dynamic sample", Type: 1}}
	g.feeds[2].items = []OnlineItem{{ID: "2", Title: "static sample", Type: 2}}
	g.pictures = []picture{{path: "local.png", name: "local sample"}}
	driver := workspaceTestDriver(t, g)
	for _, entry := range []struct {
		label string
		tab   int
	}{{"动态壁纸", 1}, {"静态壁纸", 2}, {"本地目录", 0}, {"动态壁纸", 1}} {
		clickGalleryControl(t, driver, entry.label, gfx.PointerButtonPrimary)
		if g.tab != entry.tab {
			t.Fatalf("tab = %d, want %d", g.tab, entry.tab)
		}
	}
	if len(g.pictures) != 1 || len(g.feeds[1].items) != 1 || len(g.feeds[2].items) != 1 {
		t.Fatal("switching tabs discarded loaded media")
	}
}

func TestWorkspaceOnlineContextFavorite(t *testing.T) {
	g := workspaceTestGallery(t)
	g.application, g.downloads = &app.Application{}, &DownloadManager{}
	var err error
	g.favorites, err = NewFavoritesStore(filepath.Join(t.TempDir(), "favorites.json"))
	if err != nil {
		t.Fatal(err)
	}
	g.tab, g.feeds[2].loaded = 2, true
	g.feeds[2].items = []OnlineItem{{ID: "42", Title: "favorite sample", Type: 2}}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "预览 favorite sample", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "加入收藏", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.favorites.Contains("42") && g.status != "" })
	if g.previewIntent != 0 || g.preview != nil {
		t.Fatal("context menu favorite unexpectedly requested a preview")
	}
}

func TestWorkspaceOnlinePaging(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Cursor string `json:"cursor"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		requests.Add(1)
		page := OnlinePage{}
		start, end := 1, 41
		if body.Cursor == "page-two" {
			start, end = 41, 44
		} else {
			page.NextCursor, page.HasMore = "page-two", true
		}
		for id := start; id < end; id++ {
			page.Items = append(page.Items, OnlineItem{ID: fmt.Sprint(id), Title: fmt.Sprintf("sample %d", id)})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": page})
	}))
	t.Cleanup(server.Close)
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "静态壁纸", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.feeds[2].loaded && !g.feeds[2].loading })
	if len(g.feeds[2].items) != 40 {
		t.Fatalf("first page has %d items", len(g.feeds[2].items))
	}
	g.feeds[2].lists[0].ScrollToEnd()
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	waitWorkspace(t, driver, func() bool {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		return len(g.feeds[2].items) == 43 && !g.feeds[2].loading
	})
	if g.feeds[2].hasMore || requests.Load() != 2 {
		t.Fatalf("paging state: hasMore=%v requests=%d", g.feeds[2].hasMore, requests.Load())
	}
}

func TestWorkspaceLocalDeleteConfirmation(t *testing.T) {
	g := workspaceTestGallery(t)
	path := filepath.Join(t.TempDir(), "delete sample.png")
	if err := os.WriteFile(path, []byte("temporary sample"), 0600); err != nil {
		t.Fatal(err)
	}
	g.pictures = []picture{{path: path, name: "delete sample.png"}}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "预览 delete sample.png", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "删除…", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "取消", gfx.PointerButtonPrimary)
	if _, err := os.Stat(path); err != nil || len(g.pictures) != 1 || g.deleteOpen {
		t.Fatalf("cancel changed local file: %v", err)
	}
	clickGalleryControl(t, driver, "预览 delete sample.png", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "删除…", gfx.PointerButtonPrimary)
	// 直接展示永久删除确认，避免测试触碰真实系统回收站。
	g.permanentDelete = true
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	clickGalleryControl(t, driver, "永久删除", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return !g.deleting && len(g.pictures) == 0 })
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("confirmed file still exists: %v", err)
	}
}

func TestWorkspaceVirtualGridPaintsVisibleCards(t *testing.T) {
	g := workspaceTestGallery(t)
	const total = 10000
	painted := 0
	last := -1
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
		painted = 0
		ui.Column(c).Fill().Children(func() {
			g.grid(c, &g.localList, total, func(c ui.C, index int, width float32) {
				painted++
				last = max(last, index)
				ui.Column(c.KeyInt(index)).Width(width).Height(120).Children(func() {
					ui.Text(c, fmt.Sprintf("card %d", index))
				})
			})
		})
	}})
	driver, err := app.NewDriver(ui.Configure(page, app.Config{Width: 920, Height: 640}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if painted <= 0 || painted > 100 {
		t.Fatalf("painted %d cards from %d entries", painted, total)
	}
	g.localList.ScrollToEnd()
	for range 3 {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
	}
	if painted <= 0 || painted > 100 || last != total-1 {
		t.Fatalf("end paint: cards=%d last=%d", painted, last)
	}
}
