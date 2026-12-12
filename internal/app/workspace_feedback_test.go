//go:build !darwin || vivahead

package app

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/ui"
)

func TestCoverFavoriteShortcut(t *testing.T) {
	for _, local := range []bool{false, true} {
		t.Run(fmt.Sprint(local), func(t *testing.T) {
			g := workspaceTestGallery(t)
			var err error
			g.favorites, err = NewFavoritesStore(filepath.Join(t.TempDir(), "favorites.json"))
			if err != nil {
				t.Fatal(err)
			}
			item := OnlineItem{ID: "42", Title: "Sample", Type: 1}
			if local {
				g.pictures = []picture{{path: "local.png", name: item.Title}}
				item = localFavoriteItem(g.pictures[0])
			} else {
				g.tab = 1
				g.feeds[1].loaded = true
				g.feeds[1].items = []OnlineItem{item}
			}
			driver := workspaceTestDriver(t, g)
			for _, want := range []bool{true, false} {
				for _, hit := range driver.Snapshot().Hits {
					if hit.Label == tr("预览 ")+item.Title && !hit.IsLabel {
						b := hit.Bounds
						if err := driver.Move(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
							t.Fatal(err)
						}
					}
				}
				if err := driver.Advance(time.Second); err != nil {
					t.Fatal(err)
				}
				label := tr("加入收藏")
				if !want {
					label = tr("取消收藏")
				}

				clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
				waitWorkspace(t, driver, func() bool { return g.favorites.Contains(item.ID) == want })
				if g.detailPage != nil || g.previewIntent != 0 || g.status != "" {
					t.Fatal("favorite triggered preview")
				}
			}
		})
	}
}

func TestThumbnailRetryIsScoped(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab = 2
	g.feeds[2].loaded = true
	g.feeds[2].items = []OnlineItem{{ID: "one", Type: 2}}
	g.thumbFailed = map[string]bool{"online:one": true, "online:other": true}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, tr("重试"), gfx.PointerButtonPrimary)
	if g.thumbFailed["online:one"] || !g.thumbFailed["online:other"] || g.detailPage != nil {
		t.Fatal("retry affected unrelated cards or opened detail")
	}
}

func TestWorkspaceFeedStates(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, lang := range []string{"zh-Hans", "en", "zh-Hant", "ja", "ko"} {
		t.Run(lang, func(t *testing.T) {
			setLanguage(lang)
			g := workspaceTestGallery(t)
			g.tab = 2
			f := &g.feeds[2]
			f.loading = true
			driver := workspaceTestDriver(t, g)
			check := func(label string) {
				t.Helper()
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				for _, v := range driver.Snapshot().Texts {
					if v.Value == label {
						return
					}
				}
				t.Fatalf("missing state: %s", label)
			}
			check(tr("加载中…"))
			if len(f.viewed) > 0 || len(f.items) > 0 {
				t.Fatal("loading placeholders changed feed")
			}
			f.loaded, f.loading = true, false
			check(tr("暂无素材"))
			f.favoritesOnly = true
			check(tr("还没有收藏。将鼠标移到壁纸上，点击爱心或右键添加。"))
			g.searchPage = &searchResults{loading: true}
			check(tr("正在加载搜索结果…"))
			g.searchPage.loading, g.searchPage.loaded = false, true
			check(tr("没有找到符合条件的壁纸"))
		})
	}
}

func TestDiscoveryThemeLayout(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, lang := range []string{"zh-Hans", "en", "zh-Hant", "ja", "ko"} {
		for _, theme := range []windowTheme{"light", "dark"} {
			t.Run(lang+"/"+string(theme), func(t *testing.T) {
				setLanguage(lang)
				g := workspaceTestGallery(t)
				var err error
				g.favorites, err = NewFavoritesStore(filepath.Join(t.TempDir(), "favorites.json"))
				if err != nil {
					t.Fatal(err)
				}
				g.tab = 1
				f := &g.feeds[1]
				f.loaded, f.discovery.started = true, true
				f.discovery.categories = []browseCategory{{ID: -1, Name: "发现"}, {ID: -2, Name: "热榜"}, {ID: 3, Name: "动漫插画"}, {ID: 4, Name: "治愈"}}
				g.thumbnails = map[string]gfx.Bitmap{}
				for i := range 10 {
					id := fmt.Sprint(i)
					f.items = append(f.items, OnlineItem{ID: id, Title: "Wallpaper " + id, Type: 1, Tags: []wallpaperTag{{ID: 3, Name: "Landscape"}}})
					if i != 1 {
						g.thumbnails["online:"+id] = gfx.Bitmap{Width: 1, Height: 1, Stride: 4, Pix: []byte{byte(145 + i*10), 187, 209, 255}, ID: bitmapID.Add(1)}
					}
				}
				f.discovery.heroes = f.items[8:]
				f.discovery.ranks[0] = f.items[3:8]
				p := theme.palette()
				s, err := headless.Open(ui.Configure(ui.NewPage(ui.PageConfig{Theme: &p, View: g.page}), app.Config{Width: 1080, Height: 740}), nil, headless.Options{Scale: 1})
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				var card gfx.Rect
				for _, hit := range s.Snapshot().Hits {
					if hit.Label == tr("预览 ")+"Wallpaper 0" && !hit.IsLabel {
						card = hit.Bounds
					}
				}
				if card.Width == 0 {
					t.Fatal("missing first card")
				}
				if err := s.Move(card.X+card.Width/2, card.Y+card.Height/2); err != nil {
					t.Fatal(err)
				}
				if err := s.Advance(time.Second); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Image(); err != nil {
					t.Fatal(err)
				}
				var favorite, preview gfx.Rect
				for _, hit := range s.Snapshot().Hits {
					if hit.IsLabel || hit.Bounds.Y < card.Y || hit.Bounds.Y > card.Y+card.Height || hit.Bounds.X > card.X+card.Width {
						continue
					}
					switch hit.Label {
					case tr("加入收藏"):
						favorite = hit.Bounds
					case tr(desktopPreviewLabel):
						preview = hit.Bounds
					}
				}
				if favorite.Width == 0 || preview.Width == 0 || favorite.X+favorite.Width >= preview.X {
					t.Fatalf("overlapping or missing actions: %+v %+v", favorite, preview)
				}
			})
		}
	}
}
