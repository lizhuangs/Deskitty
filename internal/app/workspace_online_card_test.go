package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestOnlineCardHoverAndOpen(t *testing.T) {
	g := workspaceTestGallery(t)
	item := OnlineItem{ID: "42", Title: "乡间小楼", Type: 1}
	g.tab = 1
	g.feeds[1].loaded = true
	g.feeds[1].items = []OnlineItem{item}
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	g.downloads = NewDownloadManager(&OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}, t.TempDir(), t.TempDir())
	driver := workspaceTestDriver(t, g)
	bounds := func(label string) (gfx.Rect, bool) {
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == label && !hit.IsLabel {
				return hit.Bounds, true
			}
		}
		return gfx.Rect{}, false
	}
	card, ok := bounds("预览 " + item.Title)
	if !ok {
		t.Fatal("card missing")
	}
	label := "设为壁纸"
	if _, ok := bounds(label); ok {
		t.Fatal("apply visible before hover")
	}
	if err := driver.Move(card.X+6, card.Y+6); err != nil {
		t.Fatal(err)
	}
	button, ok := bounds(label)
	if !ok {
		t.Fatal("apply missing on hover")
	}
	if button.X <= card.X || button.Y <= card.Y || button.X+button.Width > card.X+card.Width || button.Y+button.Height > card.Y+card.Height {
		t.Fatalf("apply button %v outside cover %v", button, card)
	}
	if err := driver.Move(button.X+button.Width/2, button.Y+button.Height/2); err != nil {
		t.Fatal(err)
	}
	if _, ok := bounds(label); !ok {
		t.Fatal("apply disappeared under pointer")
	}
	clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
	if g.intent != 1 || g.detailPage != nil {
		t.Fatal("apply must start a wallpaper change without opening details")
	}
	waitWorkspace(t, driver, func() bool { return !g.downloadsState[item.ID].busy })
	card, ok = bounds("预览 " + item.Title)
	if !ok {
		t.Fatal("card missing after apply")
	}
	if err := driver.Move(card.X+6, card.Y+6); err != nil {
		t.Fatal(err)
	}
	if err := driver.ClickButton(card.X+6, card.Y+6, gfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if g.detailPage == nil || g.detailPage.item.ID != item.ID {
		t.Fatal("card did not open its detail")
	}
}
