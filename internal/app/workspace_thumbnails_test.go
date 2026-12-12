package app

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestThumbnailBudget(t *testing.T) {
	g := workspaceTestGallery(t)
	g.startThumbnails()
	defer g.thumbCancel()
	for _, key := range []string{"visible", "old", "pending", "recent"} {
		g.thumbKeys[key] = key
		g.thumbLimits[key] = 192
		g.cacheThumbnail(key, gfx.Bitmap{Pix: make([]byte, 8, 16)})
	}
	g.thumbVisible["visible"] = true
	g.thumbPending["pending"] = true
	g.trimThumbnails(48)
	if g.thumbBytes != 48 || g.thumbnails["old"].Pix != nil || g.thumbLimits["old"] != 0 || g.thumbKeys["old"] != "" {
		t.Fatalf("oldest offscreen thumbnail not evicted: %v, %d bytes", g.thumbOrder, g.thumbBytes)
	}
	g.cacheThumbnail("visible", gfx.Bitmap{Pix: make([]byte, 64)})
	if g.thumbBytes != 96 || len(g.thumbOrder) != 3 {
		t.Fatalf("incorrect replacement accounting: %v, %d bytes", g.thumbOrder, g.thumbBytes)
	}
	g.trimThumbnails(32)
	if g.thumbBytes != 80 || g.thumbnails["visible"].Pix == nil || g.thumbnails["pending"].Pix == nil {
		t.Fatal("evicted a visible or in-flight thumbnail")
	}
	clear(g.thumbPending)
	clear(g.thumbVisible)
	g.trimThumbnails(32)
	if g.thumbBytes != 0 || len(g.thumbOrder) != 0 {
		t.Fatal("offscreen buffers still retained")
	}
}

func TestThumbnailResolutionUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wide.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, image.NewRGBA(image.Rect(0, 0, 1280, 720)))
	if closeErr := file.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	g := workspaceTestGallery(t)
	g.pictures = []picture{{path: path, name: "wide"}}
	g.startThumbnails()
	defer g.thumbCancel()
	scale := float32(1)
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
		c.Canvas().SetPixelScale(scale)
		g.page(c)
	}})
	driver, err := app.NewDriver(ui.Configure(page, app.Config{Width: 920, Height: 640, Invalidator: &g.wake}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	waitWorkspace(t, driver, func() bool { return g.thumbnails[path].Width > 0 || len(g.thumbFailed) != 0 })
	if g.thumbBytes != 192*108*4 {
		t.Fatalf("small cover uses %d bytes, width %d, limits %v, failed %v", g.thumbBytes, g.thumbnails[path].Width, g.thumbLimits, g.thumbFailed)
	}
	for _, step := range []struct {
		size, scale float32
		width       int
	}{{30, 2, 320}, {80, 1, 480}, {120, 1, 640}, {30, 1, 640}} {
		before := g.thumbnails[path]
		scale = step.scale
		g.cardSize.Value = step.size
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		if g.thumbnails[path].Pix == nil {
			t.Fatal("old cover disappeared during resize")
		}
		waitWorkspace(t, driver, func() bool { return g.thumbnails[path].Width == step.width })
		if step.size == 30 && step.scale == 1 && before.ID != g.thumbnails[path].ID {
			t.Fatal("shrinking reloaded the cover")
		}
		if g.thumbBytes != int64(step.width*step.width*9/16*4) || len(g.thumbBusy) != 0 {
			t.Fatalf("unexpected usage after resize: %d bytes, busy=%v", g.thumbBytes, g.thumbBusy)
		}
	}
	g.removeThumbnail(path)
	if g.thumbBytes != 0 || len(g.thumbOrder) != 0 || len(g.thumbLimits) != 0 || len(g.thumbKeys) != 0 {
		t.Fatal("deleted cover retained")
	}
}

func TestThumbnailUpgradeFailureKeepsCover(t *testing.T) {
	g := workspaceTestGallery(t)
	path := filepath.Join(t.TempDir(), "missing.png")
	g.pictures = []picture{{path: path, name: "missing"}}
	g.cardSize.Value = 120
	g.startThumbnails()
	defer g.thumbCancel()
	key := path + ":0:0"
	g.thumbKeys[path], g.thumbLimits[path] = key, 192
	g.cacheThumbnail(path, gfx.Bitmap{Width: 1, Height: 1, Stride: 4, Pix: make([]byte, 4), ID: bitmapID.Add(1)})
	driver := workspaceTestDriver(t, g)
	waitWorkspace(t, driver, func() bool { return g.thumbFailed[key] })
	if g.thumbnails[path].Pix == nil || g.thumbBytes != 4 || len(g.thumbPending) > 0 {
		t.Fatal("failed upgrade invalidated the old cover")
	}
	clear(g.thumbVisible)
	g.trimThumbnails(0)
	if g.thumbFailed[key] || g.thumbBytes != 0 {
		t.Fatal("failed upgrade prevents reloading the small cover")
	}
}
