package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestGalleryActions(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "test.png")
	applied := make(chan string, 1)
	var previewPath string
	g := &gallery{
		directory: root, pictures: []picture{{path: path, name: "test.png", size: 123}},
		cardSize:     ui.SliderState{Value: 60},
		previewImage: func(path string) { previewPath = path },
		apply: func(path string) error {
			applied <- path
			return nil
		},
	}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), app.Config{
		Width: 920, Height: 640, Invalidator: &g.wake,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)

	if err := driver.QueueOpenDirectory("", app.ErrCanceled); err != nil {
		t.Fatal(err)
	}
	clickGalleryControl(t, driver, "选择目录…", gfx.PointerButtonPrimary)
	if _, opened := driver.LastOpenDirectoryRequest(); opened {
		t.Fatal("directory picker ran inside the click event pass")
	}
	if err := driver.Pump(); err != nil {
		t.Fatal(err)
	}
	if _, opened := driver.LastOpenDirectoryRequest(); !opened {
		t.Fatal("directory picker did not open on the next window wake")
	}
	if g.directory != root || len(g.pictures) != 1 {
		t.Fatal("canceling directory picker removed the current gallery")
	}
	clickGalleryControl(t, driver, "显示 ▾", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "大小：从大到小", gfx.PointerButtonPrimary)
	if !g.ascending {
		t.Fatal("click did not change ordering")
	}
	clickGalleryControl(t, driver, "预览 test.png", gfx.PointerButtonPrimary)
	if previewPath != path {
		t.Fatal("preview did not open for the selected image")
	}
	previewPath = ""
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label != "预览 test.png" {
			continue
		}
		if err := driver.Click(hit.Bounds.X+hit.Bounds.Width/2, hit.Bounds.Y+hit.Bounds.Height/4); err != nil {
			t.Fatal(err)
		}
		break
	}
	if previewPath != path {
		t.Fatal("clicking the thumbnail area did not open the preview")
	}
	clickGalleryControl(t, driver, "预览 test.png", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "设为静态壁纸", gfx.PointerButtonPrimary)
	select {
	case got := <-applied:
		if got != path {
			t.Fatalf("wallpaper path = %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("context menu did not apply wallpaper")
	}
}

func TestDirectoryPickerCanReopenAfterConfirmation(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	g := &gallery{cardSize: ui.SliderState{Value: 60}}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), app.Config{
		Width: 920, Height: 640, Invalidator: &g.wake,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	defer func() {
		if g.cancel != nil {
			g.cancel()
		}
	}()
	for _, dir := range []string{first, second} {
		if err := driver.QueueOpenDirectory(dir, nil); err != nil {
			t.Fatal(err)
		}
		clickGalleryControl(t, driver, "选择目录…", gfx.PointerButtonPrimary)
		if err := driver.Pump(); err != nil {
			t.Fatal(err)
		}
		if g.directory != dir {
			t.Fatalf("directory = %q, want %q", g.directory, dir)
		}
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if g.directory != second || g.status != "" {
		t.Fatalf("unexpected state after repaint: %q, %q", g.directory, g.status)
	}
}

func TestThumbnailGrowsWithCardSize(t *testing.T) {
	const path = "test.png"
	g := &gallery{
		directory: ".",
		pictures:  []picture{{path: path, name: path}},
		thumbnails: map[string]gfx.Bitmap{
			path: {Width: 16, Height: 9, Stride: 64, Pix: make([]byte, 16*9*4), ID: 1},
		},
		cardSize: ui.SliderState{Value: 30},
	}
	g.gridPrefs.Normal = 5
	var canvas gfx.Canvas
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), app.Config{
		Width: 920, Height: 640,
	}), &canvas)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	if len(canvas.Images()) != 1 {
		t.Fatalf("expected a thumbnail, got %d images", len(canvas.Images()))
	}
	small := canvas.Images()[0].Bounds
	g.gridPrefs.Normal = 1
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if len(canvas.Images()) != 1 {
		t.Fatalf("expected a thumbnail after resizing, got %d images", len(canvas.Images()))
	}
	large := canvas.Images()[0].Bounds
	var title gfx.Rect
	for _, label := range driver.Snapshot().Texts {
		if label.Value == path {
			title = label.Bounds
		}
	}
	if title.Height <= 0 || title.Y < large.Y+large.Height/2 || title.Bottom() > large.Bottom() {
		t.Fatalf("title must be inside the bottom of the thumbnail: title=%+v image=%+v", title, large)
	}
	if large.Width < 500 || large.Height < 280 || large.Height <= small.Height*3 {
		t.Fatalf("thumbnail did not grow enough: %+v to %+v", small, large)
	}
	if large.Width*9 != large.Height*16 {
		t.Fatalf("thumbnail aspect ratio changed: %+v", large)
	}
}

func TestGalleryVideoFilterAndPreview(t *testing.T) {
	var preview string
	g := &gallery{
		directory: ".",
		pictures: []picture{
			{path: "photo.png", name: "photo.png"},
			{path: "clip.mp4", name: "clip.mp4", isVideo: true},
		},
		cardSize:     ui.SliderState{Value: 60},
		previewVideo: func(path string) { preview = path },
	}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), app.Config{
		Width: 920, Height: 640,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	clickGalleryControl(t, driver, "视频", gfx.PointerButtonPrimary)
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "预览 photo.png" {
			t.Fatal("video filter left an image card visible")
		}
	}
	clickGalleryControl(t, driver, "预览 clip.mp4", gfx.PointerButtonPrimary)
	if preview != "clip.mp4" {
		t.Fatalf("video preview received %q", preview)
	}
	clickGalleryControl(t, driver, "预览 clip.mp4", gfx.PointerButtonSecondary)
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "设为动态壁纸" {
			return
		}
	}
	t.Fatal("video card did not expose the dynamic wallpaper action")
}

func clickGalleryControl(t *testing.T, driver *app.Driver, label string, button gfx.PointerButton) {
	t.Helper()
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == label && !hit.IsLabel && !hit.Backdrop && !hit.ID.IsZero() {
			bounds := hit.Bounds
			if err := driver.ClickButton(bounds.X+bounds.Width/2, bounds.Y+bounds.Height/2, button); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("missing control %q", label)
}
