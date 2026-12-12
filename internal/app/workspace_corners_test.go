//go:build !darwin || vivahead

package app

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/ui"
)

func TestWallpaperCoverShadeAndPreview(t *testing.T) {
	g := workspaceTestGallery(t)
	item := OnlineItem{ID: "bright"}
	g.thumbnails = map[string]gfx.Bitmap{"online:bright": {Width: 1, Height: 1, Stride: 4, Pix: []byte{255, 255, 255, 255}, ID: bitmapID.Add(1)}}
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
		ui.Column(c).Fill().Children(func() { g.onlineCard(c, item, 320) })
	}})
	s, err := headless.Open(ui.Configure(page, app.Config{Width: 360, Height: 220}), nil, headless.Options{Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	frame, err := s.Image()
	if err != nil {
		t.Fatal(err)
	}
	if frame.RGBAAt(160, 80).R != 255 || frame.RGBAAt(160, 160).R >= 150 || frame.RGBAAt(302, 20).R != 255 {
		t.Fatal("expected a shaded title area and no idle preview button")
	}
	if err := s.Move(150, 90); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Image(); err != nil {
		t.Fatal(err)
	}
	if err := s.Advance(time.Second); err != nil {
		t.Fatal(err)
	}
	frame, err = s.Image()
	if err != nil {
		t.Fatal(err)
	}
	if frame.RGBAAt(302, 20).R >= 200 {
		t.Fatal("preview button missing on hover")
	}
}

func TestWallpaperCoverRoundedPixels(t *testing.T) {
	g := workspaceTestGallery(t)
	bitmap := gfx.Bitmap{Width: 1, Height: 1, Stride: 4, Pix: []byte{24, 80, 128, 255}, ID: bitmapID.Add(1)}
	item := OnlineItem{ID: "sample"}
	g.thumbnails = map[string]gfx.Bitmap{"online:sample": bitmap}
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
		ui.Row(c).Fill().Pad(10).Gap(10).Background(c.Theme().Background).Children(func() {
			g.coverCard(c, "sample", gfx.Item(1), "", 160, bitmap, false, downloadStatus{}, nil, nil, nil, "")
			g.discoveryMain(c, &discoveryDetail{item: item, image: bitmap}, 160)
			ui.Column(c).Background(c.Theme().Card).Children(func() {
				g.rankCoverCard(c, item, 2, 160, 30, false)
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
	if frame.RGBAAt(383, 12) != frame.RGBAAt(351, 11) || frame.RGBAAt(406, 25) != frame.RGBAAt(90, 20) {
		t.Fatal("rank thumbnail is missing or its corner is not rounded")
	}
}

func TestWallpaperCornersAtFractionalSizes(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2} {
		for _, kind := range []string{"card", "rank", "detail"} {
			t.Run(fmt.Sprintf("%s/%.2f", kind, scale), func(t *testing.T) {
				g := workspaceTestGallery(t)
				bitmap := gfx.Bitmap{Width: 16, Height: 9, Stride: 64, Pix: make([]byte, 16*9*4), ID: bitmapID.Add(1)}
				for i := 0; i < len(bitmap.Pix); i += 4 {
					bitmap.Pix[i+2], bitmap.Pix[i+3] = 36, 255
				}
				item := OnlineItem{ID: "round"}
				g.thumbnails = map[string]gfx.Bitmap{"online:round": bitmap}
				const x, y, w = float32(11.4), float32(13.75), float32(161.5)
				h := w * 9 / 16
				radius := 16.
				if kind != "detail" {
					radius = 12
				}
				page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
					bg := c.Theme().Background
					if kind == "rank" {
						bg = c.Theme().Card
					}
					ui.Column(c).Fill().Background(bg).Children(func() {
						ui.Column(c).Absolute().Left(x).Top(y).Width(w).Children(func() {
							switch kind {
							case "card":
								g.coverCard(c, "sample", gfx.Item(1), "", w, bitmap, false, downloadStatus{}, nil, nil, nil, "")
							case "rank":
								g.rankCoverCard(c, item, 1, w, h, true)
							case "detail":
								g.discoveryMain(c, &discoveryDetail{item: item, image: bitmap}, w)
							}
						})
					})
				}})
				session, err := headless.Open(ui.Configure(page, app.Config{Width: 240, Height: 220}), nil, headless.Options{Scale: scale})
				if err != nil {
					t.Fatal(err)
				}
				defer session.Close()
				frame, err := session.Image()
				if err != nil {
					t.Fatal(err)
				}
				pixel := func(a float32) int { return int(math.Round(float64(a) * scale)) }
				layout := wallpaperPixelLayout{scale: float32(scale)}
				left, bottom := pixel(layout.edge(x, 1)), pixel(layout.edge(y+h, -1))
				right, top := pixel(layout.edge(x+w, -1)), pixel(layout.edge(y, 1))
				midX := pixel(x + w/2)
				bg := frame.RGBAAt(3, 3)
				inside := frame.RGBAAt(midX, bottom-4)
				if edge := frame.RGBAAt(midX, bottom-1); edge != inside || inside == bg {
					t.Errorf("bottom edge=%v, interior=%v background=%v", edge, inside, bg)
				}
				for px := left; px < right; px++ {
					if below := frame.RGBAAt(px, bottom); below != bg {
						t.Fatalf("unexpected pixel below card at %d: %v, want %v", px, below, bg)
					}
				}
				r := radius * scale
				var mixed int
				for dy := 0; dy < int(r); dy++ {
					for dx := 0; dx < int(r); dx++ {
						d := math.Hypot(r-float64(dx)-.5, r-float64(dy)-.5) - r
						p := frame.RGBAAt(left+dx, bottom-1-dy)
						// 弧线外完整像素应和页面一致，边缘至少有半径一半数量的过渡像素。
						if d > .8 {
							for _, point := range [4][2]int{{left + dx, top + dy}, {right - 1 - dx, top + dy}, {left + dx, bottom - 1 - dy}, {right - 1 - dx, bottom - 1 - dy}} {
								if color := frame.RGBAAt(point[0], point[1]); color != bg {
									t.Fatalf("outside corner at %v = %v, want %v", point, color, bg)
								}
							}
						}
						if math.Abs(d) < 1 && p.R > min(inside.R, bg.R)+3 && p.R < max(inside.R, bg.R)-3 {
							mixed++
						}
					}
				}
				if mixed < int(r*.5) {
					t.Errorf("only %d blended pixels on radius %.1f", mixed, r)
				}
			})
		}
	}
}
