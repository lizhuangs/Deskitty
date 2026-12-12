package app

import (
	"fmt"
	"testing"

	"github.com/vivaui/viva/gfx"
)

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
			for _, step := range []int{1, 12, 23, 3, 22, 0} {
				if err := driver.Move(x+float32(step)*(track.Width-16)/23, y); err != nil {
					t.Fatal(err)
				}
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				want := 25 - step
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
	g.thumbPending["1"] = true
	g.cacheThumbnail("0", bitmap)
	if len(g.thumbnails) != 96 || len(g.thumbOrder) != 96 || g.thumbKeys["1"] != "1" || g.thumbnails["0"].Pix == nil {
		t.Fatal("cache did not shrink safely after resize")
	}
}
