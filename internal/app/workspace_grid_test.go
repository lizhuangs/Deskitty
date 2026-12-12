package app

import (
	"fmt"
	"testing"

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
			for _, step := range []struct{ width, size int }{{920, 60}, {1400, 60}, {1280, 30}, {920, 30}} {
				g.cardSize.Value = float32(step.size)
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
	g.cardSize.Value = gridCardSize(1869, 4)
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
		g.cardSize.Value = gridCardSize(1869, columns)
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
	for _, tc := range []struct{ width, want int }{
		{460, 2}, {1920, 12}, {3072, 15}, {3840, 15}, {7680, 15},
	} {
		if got := gridColumns(float32(tc.width-51), minCardSize); got != tc.want {
			t.Errorf("window %d: got %d columns, want %d", tc.width, got, tc.want)
		}
	}
}

func TestGridCardSizeRoundTrip(t *testing.T) {
	for _, available := range []float32{1, 269, 814, 1485.5, 1869, 3021, 3789, 7629} {
		least, most := gridColumns(available, maxCardSize), gridColumns(available, minCardSize)
		previous := float32(0)
		for columns := most; columns >= least; columns-- {
			size := gridCardSize(available, columns)
			if size <= previous || size < minCardSize || size > maxCardSize || gridColumns(available, size) != columns {
				t.Fatalf("width %v: %d columns mapped to size %v", available, columns, size)
			}
			previous = size
		}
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
				if got := gridColumns(3789, g.cardSize.Value); got != want {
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
