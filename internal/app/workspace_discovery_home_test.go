package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
)

func TestWorkspaceWideDiscoveryLayout(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab = 1
	g.gridPrefs.Normal = 3
	feed := &g.feeds[g.tab]
	feed.loaded, feed.discovery.started = true, true
	for i := range 30 {
		item := OnlineItem{ID: fmt.Sprint(i + 1), Title: fmt.Sprintf("素材 %d", i+1), Type: 1}
		feed.items = append(feed.items, item)
	}
	feed.discovery.ranks[0] = feed.items[10:15]
	feed.discovery.heroes = feed.items[:1]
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
		right := float32(driver.Snapshot().Width - 20 - workspaceScrollbarWidth)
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
	advance := func(d time.Duration) map[string]gfx.Rect {
		t.Helper()
		if err := driver.Advance(d); err != nil {
			t.Fatal(err)
		}
		return paint()
	}
	mid := advance(60 * time.Millisecond)["素材 12"]
	if mid.Y >= strip.Y || mid.Height <= strip.Height || mid.Height >= top.Height {
		t.Fatalf("expected intermediate height between %v and %v, got %v", strip, top, mid)
	}
	hovered := advance(time.Second)
	if hovered["素材 12"].Height != top.Height || hovered["素材 11"].Height != strip.Height {
		t.Fatal("hover did not transfer the expanded card")
	}
	move := func(x, y float32) {
		t.Helper()
		if err := driver.Move(x, y); err != nil {
			t.Fatal(err)
		}
	}
	last := hovered["素材 15"]
	move(last.X+10, last.Y+last.Height/2)
	last = advance(time.Second)["素材 15"]
	move(last.X+10, last.Y-2)
	if advance(time.Second)["素材 15"].Height != top.Height {
		t.Fatal("crossing the gap collapsed the last card")
	}
	fourth := paint()["素材 14"]
	move(fourth.X+10, fourth.Y+fourth.Height/2)
	// 缩略行使用分数坐标，大图的 wallpaperPanel 会将边缘对齐到像素。
	if got := advance(60 * time.Millisecond)["素材 14"]; got.Y != pixelEdge(fourth.Y) || got.Height <= fourth.Height || got.Height >= top.Height {
		t.Fatalf("expected fourth card to expand downwards, got %v", got)
	}
	if advance(time.Second)["素材 14"].Height != top.Height {
		t.Fatal("fourth card did not finish expanding")
	}
	move(hero.X+20, hero.Y+20)
	if got := advance(time.Second)["素材 11"]; got != top {
		t.Fatalf("leaving the ranking did not restore the first item: %v", got)
	}
	third := bounds["预览 素材 4"]
	if top.X != third.X || top.Width != third.Width || hero.X+hero.Width+gridGap != top.X {
		t.Fatalf("misaligned grid: hero=%v leader=%v third=%v", hero, top, third)
	}
	feed.category = 5
	checkRow(paint())
	feed.discovery.fullRank = true
	checkRow(paint())
}

func TestLocalizedRankHoverActions(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, locale := range []string{"zh-Hans", "en", "zh-Hant", "ja", "ko"} {
		t.Run(locale, func(t *testing.T) {
			setLanguage(locale)
			g := workspaceTestGallery(t)
			g.tab = 1
			f := &g.feeds[1]
			f.loaded, f.discovery.started = true, true
			f.discovery.heroes = []OnlineItem{{ID: "hero", Title: "Hero"}}
			f.discovery.ranks[0] = []OnlineItem{{ID: "one", Title: "First"}, {ID: "two", Title: "Second"}}
			driver := workspaceTestDriver(t, g)
			hover := func(label string, within gfx.Rect) gfx.Rect {
				t.Helper()
				for _, hit := range driver.Snapshot().Hits {
					b := hit.Bounds
					if hit.IsLabel || hit.Label != label || b.X < within.X || b.Y < within.Y {
						continue
					}
					if within.Width > 0 && (b.X+b.Width > within.X+within.Width || b.Y+b.Height > within.Y+within.Height) {
						continue
					}
					if err := driver.Move(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
						t.Fatal(err)
					}
					if err := driver.Advance(time.Second); err != nil {
						t.Fatal(err)
					}
					if f.discovery.expandedRankCard != 1 {
						t.Fatalf("lost expansion over %q", label)
					}
					return b
				}
				t.Fatalf("missing %q within %v", label, within)
				return gfx.Rect{}
			}
			row := hover("Second", gfx.Rect{})
			card := hover("Second", gfx.Rect{})
			if card.Height <= row.Height {
				t.Fatal("second item did not expand")
			}
			hover(tr(desktopPreviewLabel), card)
			hover(tr("设为壁纸"), card)
			clickGalleryControl(t, driver, tr("新品飙升"), gfx.PointerButtonPrimary)
			if f.discovery.rank != 1 || f.discovery.expandedRankCard != 0 {
				t.Fatal("switching ranks did not reset expansion")
			}
		})
	}
}

func TestDiscoveryCarouselAndMixedRows(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab, g.gridPrefs.Normal = 1, 3
	f := &g.feeds[1]
	f.loaded, f.discovery.started = true, true
	f.discovery.heroes = []OnlineItem{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}, {ID: "c", Title: "C"}}
	for i := range 14 {
		id := fmt.Sprint(i)
		f.items = append(f.items, OnlineItem{ID: id, Title: id})
	}
	driver := workspaceTestDriver(t, g)
	if err := driver.Resize(1000, 2100); err != nil {
		t.Fatal(err)
	}
	clickGalleryControl(t, driver, "切换到第 3 张", gfx.PointerButtonPrimary)
	if f.discovery.hero != 2 || g.detailPage != nil {
		t.Fatal("indicator click did not select the third slide")
	}
	if err := driver.Advance(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	if f.discovery.hero != 0 {
		t.Fatal("carousel did not wrap")
	}
	clickGalleryControl(t, driver, "上一张", gfx.PointerButtonPrimary)
	if f.discovery.hero != 2 || g.detailPage != nil {
		t.Fatal("previous arrow did not select the last slide")
	}
	clickGalleryControl(t, driver, "下一张", gfx.PointerButtonPrimary)
	if f.discovery.hero != 0 || g.detailPage != nil {
		t.Fatal("next arrow did not select the first slide")
	}
	bounds := map[string]gfx.Rect{}
	for _, hit := range driver.Snapshot().Hits {
		if !hit.IsLabel {
			bounds[hit.Label] = hit.Bounds
		}
	}
	right, small := bounds["预览 5"], bounds["预览 3"]
	left, other := bounds["预览 9"], bounds["预览 10"]
	if right.Width < 2*small.Width || right.X <= small.X || left.Width < 2*other.Width || left.X >= other.X || other.Width == 0 {
		t.Fatalf("unexpected alternating geometry: %v %v %v %v", small, right, left, other)
	}
}

func TestWorkspaceBrowseDiscovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := "{}"
		switch r.URL.Path {
		case "/4663":
			data = `{"cards":[{"target_content_id":"900","title":"轮播封面","thumbnail_url":"poster","hero_image_url":"video","tags":[{"tag_id":149,"name":"轮播标签"}]}]}`
		case "/4667":
			var body struct {
				ID   int64 `json:"tag_id"`
				Kind int   `json:"type"`
				Size int   `json:"page_size"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID != 149 || body.Kind != 1 || body.Size != 24 {
				t.Errorf("unexpected collection request: %+v %v", body, err)
			}
			data = `{"items":[{"id":"901","title":"标签结果","type":1}],"total":"2437"}`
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
	if hero := selectedHero(f); hero.ID != "900" {
		t.Fatalf("unexpected carousel hero %+v", hero)
	}
	clickGalleryControl(t, driver, "轮播标签", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.searchPage != nil && g.searchPage.loaded })
	if p := g.searchPage; p.total != 2437 || len(p.items) != 1 || p.items[0].ID != "901" || g.detailPage != nil {
		t.Fatal("tag did not open its collection")
	}
	clickGalleryControl(t, driver, "返回", gfx.PointerButtonPrimary)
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

func TestDiscoveryCarouselUsesRecommendations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := "{}"
		switch r.URL.Path {
		case "/4663":
			data = `{"cards":[]}`
		case "/4665":
			data = `{"items":[{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"},{"id":"5"},{"id":"6"}]}`
		}
		fmt.Fprintf(w, `{"code":0,"data":%s}`, data)
	}))
	t.Cleanup(server.Close)
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	for i, label := range []string{"动态壁纸", "静态壁纸"} {
		clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
		feed := &g.feeds[i+1]
		waitWorkspace(t, driver, func() bool { return feed.loaded && feed.discovery.pending == 0 })
		if len(feed.carouselItems()) != 5 || selectedHero(feed).ID != "1" {
			t.Fatalf("%s: unexpected recommended slides %+v", label, feed.carouselItems())
		}
		clickGalleryControl(t, driver, "切换到第 5 张", gfx.PointerButtonPrimary)
		if selectedHero(feed).ID != "5" {
			t.Fatalf("%s: fifth recommendation was not selected", label)
		}
	}
}
