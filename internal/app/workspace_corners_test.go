package app

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/ui"
)

func TestWallpaperCoverRoundedPixels(t *testing.T) {
	g := workspaceTestGallery(t)
	bitmap := gfx.Bitmap{Width: 1, Height: 1, Stride: 4, Pix: []byte{24, 80, 128, 255}, ID: bitmapID.Add(1)}
	item := OnlineItem{ID: "sample"}
	g.thumbnails = map[string]gfx.Bitmap{"online:sample": bitmap}
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
		ui.Row(c).Fill().Pad(10).Gap(10).Background(c.Theme().Background).Children(func() {
			g.coverCard(c, "sample", gfx.Item(1), "", 160, bitmap, false, downloadStatus{}, nil, nil)
			g.discoveryMain(c, &discoveryDetail{item: item, image: bitmap}, 160)
			ui.Column(c).Background(c.Theme().Card).Children(func() {
				g.rankCoverCard(c, item, 2, 160, 30)
			})
		})
	}})
	s, err := headless.Open(ui.Configure(page, app.Config{Width: 540, Height: 230}), nil, headless.Options{Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	frame, err := s.Image()
	if err != nil {
		t.Fatal(err)
	}
	background := frame.RGBAAt(3, 3)
	if frame.RGBAAt(90, 55) == background {
		t.Fatal("cover is missing")
	}
	for _, p := range [][2]int{{11, 11}, {168, 11}, {11, 98}, {168, 98}, {181, 11}, {338, 11}, {181, 98}, {338, 98}} {
		if pixel := frame.RGBAAt(p[0], p[1]); pixel != background {
			t.Errorf("cover corner %v = %v, want %v", p, pixel, background)
		}
	}
	if frame.RGBAAt(351, 11) != frame.RGBAAt(508, 38) || frame.RGBAAt(351, 11) == frame.RGBAAt(430, 26) {
		t.Fatal("rank strip corners did not mask the image overlay")
	}
}
