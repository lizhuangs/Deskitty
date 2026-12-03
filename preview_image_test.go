package main

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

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
