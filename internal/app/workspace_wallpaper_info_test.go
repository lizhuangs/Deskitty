package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestWallpaperInfoFromCardAfterChangingDownloadDirectory(t *testing.T) {
	g := workspaceTestGallery(t)
	item := OnlineItem{ID: "42", Title: "海边小屋", Type: 2}
	library, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(library.Close)
	path := filepath.Join(t.TempDir(), "海边小屋_42.png")
	writeLibraryTestPNG(t, path)
	if err = library.registerOnlineFile(path, item); err != nil {
		t.Fatal(err)
	}
	g.library = library
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	g.downloads = NewDownloadManager(&OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}, t.TempDir(), t.TempDir())
	g.tab = 2
	g.feeds[2].loaded = true
	g.feeds[2].items = []OnlineItem{item}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "预览 "+item.Title, gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "详情", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool {
		return g.infoDialog != nil && g.infoDialog.data.Size != "读取中…"
	})
	if g.detailPage != nil || g.infoDialog.data.Downloaded == "未下载" || g.infoDialog.data.Resolution != "4×4" {
		t.Fatalf("unexpected metadata: %+v", g.infoDialog.data)
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	labels := map[string]bool{}
	for _, label := range driver.Snapshot().Texts {
		labels[label.Value] = true
	}
	for _, want := range []string{"标题", "分辨率", "大小", "下载时间", "ID", item.Title, item.ID, "4×4", g.infoDialog.data.Size, g.infoDialog.data.Downloaded} {
		if !labels[want] {
			t.Fatalf("missing metadata value %q", want)
		}
	}
	if err := driver.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if g.infoDialog != nil {
		t.Fatal("Escape did not close wallpaper info")
	}
}
