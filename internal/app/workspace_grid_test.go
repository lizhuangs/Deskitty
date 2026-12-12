package app

import (
	"fmt"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestGridLayoutMixedRows(t *testing.T) {
	// 5 列时每组 12 张，最后 8 张拆成两行。
	layout := newGridLayout(32, 5, 150, true, false)
	if layout.rows != 7 {
		t.Fatal(layout)
	}
	for row, first := range []int{0, 5, 12, 17, 24, 29} {
		if layout.firstItem(row+1) != first || layout.itemRow(first) != row+1 {
			t.Fatalf("row %d, first item %d", row+1, first)
		}
	}
	for _, l := range []gridLayout{layout, newGridLayout(32, 5, 150, false, true), newGridLayout(32, 2, 300, true, false)} {
		for i := range 32 {
			row := l.itemRow(i)
			if row < l.headers || row >= l.rows || l.firstItem(row) > i || l.firstItem(row+1) <= i {
				t.Fatalf("item %d misplaced in row %d of %+v", i, row, l)
			}
		}
	}
}

func TestGridKeepsItemWhileResizing(t *testing.T) {
	for _, home := range []bool{false, true} {
		g := workspaceTestGallery(t)
		g.tab = 1
		g.gridPrefs.Normal = 5
		feed := &g.feeds[1]
		feed.loaded, feed.discovery.started = true, home
		for i := range 420 {
			feed.items = append(feed.items, OnlineItem{ID: fmt.Sprint(i + 1), Title: fmt.Sprintf("card-%d", i), Type: 1})
		}
		if home {
			feed.discovery.useFeedHeroes = true
		}
		driver := workspaceTestDriver(t, g)
		list := &feed.lists[0]
		paint := func() {
			t.Helper()
			for range 8 {
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
			}
		}
		paint()
		for _, start := range []int{18, 31} {
			list.ScrollTo(start, ui.ListStart)
			paint()
			item := g.gridPositions[list].layout.firstItem(start)
			for _, step := range []struct{ width, columns int }{{920, 2}, {1400, 4}, {1280, 8}, {920, 5}} {
				g.gridPrefs.Normal = step.columns
				if err := driver.Resize(step.width, 640); err != nil {
					t.Fatal(err)
				}
				paint()
				p := g.gridPositions[list]
				row := p.layout.itemRow(item)
				if delta := p.offset - list.RowOffset(row); delta < -1 || delta > 1 {
					t.Fatalf("home=%t step=%v item=%d row=%d delta=%v position=%+v", home, step, item, row, delta, p)
				}
			}
		}
	}
}

func TestGridKeepsLowerCardInShortWindow(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab = 1
	feed := &g.feeds[1]
	feed.loaded, feed.discovery.started, feed.discovery.useFeedHeroes = true, true, true
	for i := range 200 {
		feed.items = append(feed.items, OnlineItem{ID: fmt.Sprint(i + 1), Title: fmt.Sprintf("card-%d", i), Type: 1})
	}
	g.gridPrefs.Normal = 4
	driver := workspaceTestDriver(t, g)
	if err := driver.Resize(1920, 420); err != nil {
		t.Fatal(err)
	}
	paint := func() {
		t.Helper()
		for range 10 {
			if err := driver.Paint(); err != nil {
				t.Fatal(err)
			}
		}
	}
	paint()
	feed.lists[0].ScrollTo(10, ui.ListStart)
	// 第 40 号素材由行首变成叠放的下图，最后再回到原来的行。
	for _, columns := range []int{4, 3, 4} {
		g.gridPrefs.Normal = columns
		paint()
		visible := false
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == tr("预览 ")+"card-40" && hit.Bounds.Y < 420 && hit.Bounds.Bottom() > 100 {
				visible = true
			}
		}
		if !visible {
			t.Fatalf("card-40 outside viewport at %d columns", columns)
		}
	}
}

func TestGridSmallestCardsLimitColumns(t *testing.T) {
	g := workspaceTestGallery(t)
	for _, tc := range []struct{ width, want int }{
		{460, 2}, {1920, 12}, {3072, 15}, {3840, 15}, {7680, 15},
	} {
		if _, _, got := g.onlineColumns(float32(tc.width)); got != tc.want {
			t.Errorf("window %d: got %d columns, want %d", tc.width, got, tc.want)
		}
	}
}

func TestGridRecommendedColumns(t *testing.T) {
	g := workspaceTestGallery(t)
	g.cardSize.Value = maxCardSize
	for _, tc := range []struct{ width, want int }{
		{460, 1}, {500, 2}, {899, 2}, {900, 3}, {1060, 3}, {1200, 4},
		{1600, 5}, {1920, 5}, {2200, 6}, {3072, 6}, {3840, 6},
	} {
		if got, _, _ := g.onlineColumns(float32(tc.width)); got != tc.want {
			t.Errorf("window %d: got %d columns, want %d", tc.width, got, tc.want)
		}
	}
	g.gridPrefs.Normal = 9
	for _, width := range []float32{460, 920, 1920} {
		got, _, most := g.onlineColumns(width)
		if got != min(9, most) || g.gridPrefs.Normal != 9 {
			t.Fatalf("width %v: columns=%d saved=%d", width, got, g.gridPrefs.Normal)
		}
	}
}

func TestGridWindowPreferences(t *testing.T) {
	dir := t.TempDir()
	g := workspaceTestGallery(t)
	library, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	g.library, g.tab = library, 1
	feed := &g.feeds[1]
	feed.loaded = true
	for i := range 24 {
		feed.items = append(feed.items, OnlineItem{ID: fmt.Sprint(i + 1), Title: fmt.Sprintf("item-%d", i), Type: 1})
	}
	config := app.Config{Width: 1060, Height: 840, Invalidator: &g.wake, OnMaximize: g.setMaximized}
	state := &windowState{}
	state.Configure(&config)
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), config), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	clickGalleryControl(t, driver, tr("显示 ▾"), gfx.PointerButtonPrimary)
	check := func(maximized bool, width, want int) {
		t.Helper()
		if err := driver.SetMaximized(maximized); err != nil {
			t.Fatal(err)
		}
		if err := driver.Resize(width, 840); err != nil {
			t.Fatal(err)
		}
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		if got := g.gridPositions[&feed.lists[0]].layout.columns; got != want || state.geometry.Maximized != maximized {
			t.Fatalf("maximized=%t width=%d: got %d columns, want %d", maximized, width, got, want)
		}
	}
	choose := func(width, columns int) {
		t.Helper()
		_, least, most := g.onlineColumns(float32(width))
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == tr("卡片大小") && !hit.IsLabel {
				b := hit.Bounds
				x := b.X + 8 + (b.Width-16)*float32(most-columns)/float32(most-least)
				if err := driver.Click(x, b.Y+b.Height/2); err != nil {
					t.Fatal(err)
				}
				return
			}
		}
		t.Fatal("missing slider")
	}
	check(false, 1060, 3)
	check(true, 3072, 6)
	choose(3072, 5)
	check(true, 3072, 5)
	check(false, 1060, 3)
	choose(1060, 4)
	check(true, 3072, 5)
	check(false, 460, 2)
	check(false, 1060, 4)
	g.closeWorkspace()
	reopened, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved := reopened.Settings()
	if saved.GridColumns != (gridPreferences{Normal: 4, Maximized: 5}) || saved.CardSize != minCardSize {
		t.Fatalf("unexpected saved preferences: %+v, local size %v", saved.GridColumns, saved.CardSize)
	}
}

func TestGridSliderLocalizedDrag(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, lang := range []string{"zh-Hans", "en", "zh-Hant", "ja", "ko"} {
		t.Run(lang, func(t *testing.T) {
			setLanguage(lang)
			g := workspaceTestGallery(t)
			g.tab = 1
			g.gridPrefs.Normal = 15
			g.feeds[1].loaded, g.feeds[1].discovery.started = true, true
			driver := workspaceTestDriver(t, g)
			if err := driver.Resize(3840, 2160); err != nil {
				t.Fatal(err)
			}
			clickGalleryControl(t, driver, tr("显示 ▾"), gfx.PointerButtonPrimary)
			var track gfx.Rect
			for _, hit := range driver.Snapshot().Hits {
				if hit.Label == tr("卡片大小") && !hit.IsLabel {
					track = hit.Bounds
				}
			}
			if track.Width < 200 || track.Right() > 3840 {
				t.Fatalf("unexpected slider bounds %+v", track)
			}
			x, y := track.X+8, track.Y+track.Height/2
			if err := driver.Press(x, y, gfx.PointerButtonPrimary); err != nil {
				t.Fatal(err)
			}
			// 模拟拖动开始时可见、放大后移出视口的封面。
			g.thumbVisible = map[string]bool{"edge": true}
			for _, step := range []int{1, 7, 13, 3, 12, 0} {
				if err := driver.Move(x+float32(step)*(track.Width-16)/13, y); err != nil {
					t.Fatal(err)
				}
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				want := 15 - step
				if got, _, _ := g.onlineColumns(3840); got != want {
					t.Fatalf("step %d: got %d columns, want %d", step, got, want)
				}
				found := false
				for _, line := range driver.Snapshot().Texts {
					if line.Value == fmt.Sprintf(tr("%d 列"), want) && line.Bounds.Right() <= 3840 {
						found = true
					}
				}
				if !found {
					t.Fatalf("missing localized count for %d columns", want)
				}
				if !g.thumbVisible["edge"] {
					t.Fatal("lost thumbnail protection during drag")
				}
			}
			if err := driver.Release(x, y, gfx.PointerButtonPrimary); err != nil {
				t.Fatal(err)
			}
			if err := driver.Paint(); err != nil {
				t.Fatal(err)
			}
			if g.thumbVisible["edge"] {
				t.Fatal("still protecting offscreen thumbnail after release")
			}
		})
	}
}

func TestGridThumbnailCacheProtectsVisibleCards(t *testing.T) {
	g := workspaceTestGallery(t)
	g.startThumbnails()
	defer g.thumbCancel()
	bitmap := gfx.Bitmap{Pix: []byte{1, 2, 3, 4}}
	for i := range 360 {
		key := fmt.Sprint(i)
		g.thumbKeys[key] = key
		g.cacheThumbnail(key, bitmap)
		g.scheduleThumbnail(thumbnailJob{key: key, path: key})
	}
	for i := range 120 {
		g.cacheThumbnail(fmt.Sprintf("late-%d", i), bitmap)
	}
	if len(g.thumbnails) != 376 {
		t.Fatalf("unexpected cache size %d", len(g.thumbnails))
	}
	for key := range g.thumbVisible {
		if g.thumbnails[key].Pix == nil || g.thumbKeys[key] != key {
			t.Fatalf("visible thumbnail %s was evicted", key)
		}
	}
	clear(g.thumbVisible)
	g.thumbVisible["0"] = true
	g.thumbPending["1"] = thumbnailTask{key: "1"}
	g.cacheThumbnail("0", bitmap)
	if len(g.thumbnails) != 96 || len(g.thumbOrder) != 96 || g.thumbKeys["1"] != "1" || g.thumbnails["0"].Pix == nil {
		t.Fatal("cache did not shrink safely after resize")
	}
}
