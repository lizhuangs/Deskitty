package app

import (
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestDetailPreviewBoundsWhileLoadingRecommendations(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, lang := range []string{"zh-Hans", "en", "zh-Hant", "ja", "ko"} {
		for tab, name := range map[int]string{1: "video", 2: "image"} {
			t.Run(lang+"/"+name, func(t *testing.T) {
				setLanguage(lang)
				g := workspaceTestGallery(t)
				g.tab = tab
				page := &discoveryDetail{item: OnlineItem{ID: "1", Title: "Main", Type: tab}, loadingRelated: true}
				g.detailPage = page
				driver := workspaceTestDriver(t, g)
				bounds := func() gfx.Rect {
					t.Helper()
					for _, hit := range driver.Snapshot().Hits {
						if hit.Label == tr("壁纸大图 ")+page.item.Title && !hit.IsLabel {
							return hit.Bounds
						}
					}
					t.Fatal("missing detail preview")
					return gfx.Rect{}
				}
				before := bounds()
				page.loadingRelated = false
				page.hot = []OnlineItem{{ID: "2", Title: "Hot", Type: tab}}
				page.similar = []OnlineItem{{ID: "3", Title: "Similar", Type: tab}}
				g.wake.Invalidate()
				if err := driver.Pump(); err != nil {
					t.Fatal(err)
				}
				if after := bounds(); before != after || after.Width >= onlineGridWidth(920) {
					t.Fatalf("preview bounds before = %+v, after = %+v", before, after)
				}
				if err := driver.Resize(580, 640); err != nil {
					t.Fatal(err)
				}
				if got := bounds().Width; got != onlineGridWidth(580) {
					t.Fatalf("narrow preview width = %v, want %v", got, onlineGridWidth(580))
				}
			})
		}
	}
}
