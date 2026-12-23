package app

import (
	"runtime"
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestShortcutDetailTakesPriority(t *testing.T) {
	g := workspaceTestGallery(t)
	g.openDiscoveryDetail(OnlineItem{ID: "first"})
	g.openDiscoveryDetail(OnlineItem{ID: "second"})
	g.shortcutTarget = &OnlineItem{ID: "related"}
	g.runShortcut(shortcutDownload)
	if g.downloadsState["second"].message != tr("下载服务不可用") || g.intent != 0 || len(g.downloadsState) != 1 {
		t.Fatalf("unexpected download target: %+v", g.downloadsState)
	}
	g.runShortcut(shortcutWallpaper)
	if g.intent != 1 || len(g.downloadsState) != 1 {
		t.Fatal("apply did not use the detail item")
	}
	g.runShortcut(shortcutBack)
	if g.detailPage == nil || g.detailPage.item.ID != "first" {
		t.Fatal("back skipped the previous detail")
	}
	g.runShortcut(shortcutBack)
	if g.detailPage != nil {
		t.Fatal("back did not return to the list")
	}
}

func TestShortcutHoveredLocalCard(t *testing.T) {
	g := workspaceTestGallery(t)
	g.applying = true // 只检查排队的请求，避免修改系统壁纸。
	g.pictures = []picture{{name: "first", path: "first.png"}, {name: "second", path: "second.mp4", isVideo: true}}
	driver := workspaceTestDriver(t, g)
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == tr("预览 ")+"second" && !hit.IsLabel {
			b := hit.Bounds
			if err := driver.Move(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if g.shortcutTarget == nil || g.shortcutTarget.localPath != "second.mp4" {
		t.Fatalf("wrong hover target: %+v", g.shortcutTarget)
	}
	g.runShortcut(shortcutDownload)
	if len(g.downloadsState) > 0 {
		t.Fatal("local download should be ignored")
	}
	// Windows 的桌面试用会操作真实桌面，其他平台可以直接替换预览回调。
	if runtime.GOOS != "windows" {
		var previewed string
		g.previewVideo = func(path string) { previewed = path }
		if _, err := driver.ShortcutChord(gfx.ModifierControl, 'p'); err != nil {
			t.Fatal(err)
		}
		if previewed != "second.mp4" {
			t.Fatalf("wrong preview: %q", previewed)
		}
	}
	if err := driver.Key(gfx.KeyEnter, gfx.ModifierControl); err != nil {
		t.Fatal(err)
	}
	if req := g.waitingApply; req == nil || req.path != "second.mp4" || !req.video {
		t.Fatalf("wrong apply request: %+v", req)
	}
	if err := driver.Move(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if g.shortcutTarget != nil {
		t.Fatal("previously hovered item retained")
	}
}
