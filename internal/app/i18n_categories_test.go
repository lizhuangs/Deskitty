package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestCategoryLabels(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, tc := range []struct{ language, discover, ranking, portrait string }{
		{"zh-Hans", "发现", "排行榜", "美女人像"},
		{"en", "Discover", "Trending", "Portraits"},
		{"zh-Hant", "探索", "熱門榜", "美女人像"},
		{"ja", "見つける", "ランキング", "女性ポートレート"},
		{"ko", "둘러보기", "인기 순위", "여성 인물"},
	} {
		setLanguage(tc.language)
		for name := range categoryTranslations {
			if label := categoryLabel(name); label == "" {
				t.Errorf("empty category label for %q in %s", name, tc.language)
			}
		}
		for name, want := range map[string]string{
			"发现": tc.discover, "排行榜": tc.ranking, "美女人像": tc.portrait,
			"新上架的分类": "新上架的分类", "设置": "设置",
		} {
			if got := categoryLabel(name); got != want {
				t.Errorf("categoryLabel(%q) in %s = %q, want %q", name, tc.language, got, want)
			}
		}
	}
	setLanguage("en")
	for name, want := range map[string]string{
		"热榜": "Trending", "动漫插画": "Anime & Art", "治愈": "Relaxing", "科幻未来": "Sci-Fi",
		"萌宠": "Cute Pets", "风光美景": "Scenery", "游戏": "Gaming",
	} {
		if got := categoryLabel(name); got != want {
			t.Errorf("categoryLabel(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestLocalizedCategoryFilters(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	setLanguage("en")
	for _, tc := range []struct {
		tab, id      int
		source, name string
	}{{1, 3, "趣味打工人", "Work Humor"}, {2, 8, "高级设计", "Design"}} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var filter struct {
					Kind int `json:"type"`
					ID   int `json:"category_l1_id"`
				}
				if err := json.NewDecoder(r.Body).Decode(&filter); err != nil || r.URL.Path != "/4665" ||
					filter.Kind != tc.tab || filter.ID != tc.id {
					t.Errorf("unexpected category request: %s %+v %v", r.URL.Path, filter, err)
				}
				fmt.Fprint(w, `{"code":0,"data":{"items":[{"id":"selected"}]}}`)
			}))
			t.Cleanup(server.Close)
			g := workspaceTestGallery(t)
			g.tab = tc.tab
			g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
			feed := &g.feeds[tc.tab]
			feed.loaded, feed.discovery.started = true, true
			feed.discovery.categories = []browseCategory{
				{-1, "发现"}, {-2, "热榜"}, {2, "动漫插画"}, {5, "治愈"}, {4, "科幻未来"},
				{7, "美女人像"}, {6, "萌宠"}, {1, "风光美景"}, {22, "游戏"}, {tc.id, tc.source},
			}
			driver := workspaceTestDriver(t, g)
			if err := driver.Resize(520, 640); err != nil {
				t.Fatal(err)
			}
			var first, last gfx.Rect
			for _, hit := range driver.Snapshot().Hits {
				if !hit.IsLabel {
					switch hit.Label {
					case "Discover":
						first = hit.Bounds
					case tc.name:
						last = hit.Bounds
					}
				}
			}
			if first.Width == 0 || last.Width == 0 || last.Y <= first.Y || last.X+last.Width > 520 {
				t.Fatalf("translated categories should wrap inside the window: first=%+v last=%+v", first, last)
			}
			clickGalleryControl(t, driver, tc.name, gfx.PointerButtonPrimary)
			waitWorkspace(t, driver, func() bool { return feed.loaded && feed.category == tc.id })
			if len(feed.items) != 1 || feed.items[0].ID != "selected" || feed.discovery.categories[9].Name != tc.source {
				t.Fatal("localized category lost its original data or failed to load results")
			}
		})
	}
}
