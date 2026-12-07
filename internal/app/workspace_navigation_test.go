package app

import (
	"fmt"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestWorkspaceScrollbarAndBackToTop(t *testing.T) {
	for _, tab := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(tab), func(t *testing.T) {
			g := workspaceTestGallery(t)
			g.tab = tab
			g.feeds[tab].loaded = true
			for i := range 200 {
				id := fmt.Sprint(i)
				g.pictures = append(g.pictures, picture{path: id, name: id})
				g.feeds[tab].items = append(g.feeds[tab].items, OnlineItem{ID: id, Title: id, Type: tab})
			}
			driver := workspaceTestDriver(t, g)
			var bar gfx.Rect
			for _, hit := range driver.Snapshot().Hits {
				if hit.Label == "素材列表滚动条" {
					bar = hit.Bounds
					break
				}
			}
			if bar.Width != workspaceScrollbarWidth {
				t.Fatalf("missing visible scrollbar: %+v", bar)
			}
			x, y := bar.X+bar.Width/2, bar.Y+bar.Height/2
			if err := driver.Press(x, y, gfx.PointerButtonPrimary); err != nil {
				t.Fatal(err)
			}
			if err := driver.Move(x, y+180); err != nil {
				t.Fatal(err)
			}
			if err := driver.Release(x, y+180, gfx.PointerButtonPrimary); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
			}
			state := &g.localList
			if tab != 0 {
				state = &g.feeds[tab].lists[0]
			}
			if first, _ := state.Visible(); first <= 0 {
				t.Fatal("dragging scrollbar did not move list")
			}
			for _, text := range driver.Snapshot().Texts {
				if text.Value == "回到顶部" {
					t.Fatal("back-to-top button must paint an icon, not its accessible label")
				}
			}
			clickGalleryControl(t, driver, "回到顶部", gfx.PointerButtonPrimary)
			for range 2 {
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
			}
			if first, _ := state.Visible(); first != 0 {
				t.Fatalf("top row=%d", first)
			}
		})
	}
}
