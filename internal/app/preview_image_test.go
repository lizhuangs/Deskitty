package app

import (
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestLocalPreviewFooter(t *testing.T) {
	g := workspaceTestGallery(t)
	path := filepath.Join(t.TempDir(), "森林.png")
	writeLibraryTestPNG(t, path)
	model := imagePreview{footer: g.localPreviewFooter(picture{name: filepath.Base(path), path: path})}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: model.view}), app.Config{Width: 920, Height: 640}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	labels := map[string]bool{}
	for _, text := range driver.Snapshot().Texts {
		if text.Bounds.Y > 550 {
			labels[text.Value] = true
		}
	}
	if !labels["森林.png"] || !labels["4×4"] || !labels["设为壁纸"] || (desktopPreviewLabel != "预览" && !labels[desktopPreviewLabel]) {
		t.Fatalf("unexpected local preview footer: %v", labels)
	}
}

func TestImagePreviewShowsCachedBitmapImmediately(t *testing.T) {
	seed := gfx.Bitmap{Width: 16, Height: 9, Stride: 64, Pix: make([]byte, 16*9*4), ID: 123}
	model := &imagePreview{bitmap: seed, status: "正在加载高清图…"}
	var canvas gfx.Canvas
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: model.view}), app.Config{Width: 1180, Height: 780}), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	if len(canvas.Images()) != 1 {
		t.Fatalf("cached preview not painted on first frame: %d", len(canvas.Images()))
	}
	model.bitmap = gfx.Bitmap{Width: 160, Height: 90, Stride: 640, Pix: make([]byte, 160*90*4), ID: 124}
	model.status = ""
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if len(canvas.Images()) != 1 {
		t.Fatal("high resolution replacement lost image")
	}
}

func TestOnlinePreviewFooter(t *testing.T) {
	g := workspaceTestGallery(t)
	item := OnlineItem{ID: "42", Title: "森林", quality: "url_2k", Resolutions: map[string]string{"url_4k": "high", "url_2k": "medium"}}
	model := imagePreview{footer: g.previewFooter(item)}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: model.view}), app.Config{Width: 920, Height: 640}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	for _, label := range []string{item.Title, "2K", desktopPreviewLabel, "设为壁纸"} {
		found := false
		for _, text := range driver.Snapshot().Texts {
			if text.Value == label && text.Bounds.Y > 550 {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing footer text %q", label)
		}
	}
	clickGalleryControl(t, driver, "设为壁纸", gfx.PointerButtonPrimary)
	if g.intent != 1 {
		t.Fatal("footer apply action did not reach the gallery")
	}
}
