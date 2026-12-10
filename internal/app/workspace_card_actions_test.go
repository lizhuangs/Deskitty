package app

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/video"
)

func TestDetailMainContextMenu(t *testing.T) {
	g := workspaceTestGallery(t)
	item := OnlineItem{ID: "42", Title: "测试壁纸", Type: 1}
	g.tab = 1
	var frames bytes.Buffer
	if err := gif.Encode(&frames, image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	decoder, err := video.NewGIFDecoder(frames.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	player := video.NewDecoder(decoder)
	t.Cleanup(func() { _ = player.Close() })
	check := func(t *testing.T, detail *discoveryDetail) {
		g.detailPage = detail
		g.tab = detail.item.Type
		before := g.previewIntent
		driver := workspaceTestDriver(t, g)
		g.application = &app.Application{}
		g.downloads = NewDownloadManager(nil, t.TempDir(), t.TempDir())
		clickGalleryControl(t, driver, "壁纸大图 "+item.Title, gfx.PointerButtonPrimary)
		if g.previewIntent != before+1 {
			t.Fatal("loaded media did not receive the preview click")
		}
		g.previewCancel()
		g.application, g.downloads = nil, nil
		clickGalleryControl(t, driver, "壁纸大图 "+item.Title, gfx.PointerButtonSecondary)
		clickGalleryControl(t, driver, "详情", gfx.PointerButtonPrimary)
		if g.infoDialog == nil || g.infoDialog.data.ID != item.ID {
			t.Fatal("detail image menu did not open the current wallpaper information")
		}
		g.closeWallpaperInfo()
	}
	t.Run("video", func(t *testing.T) { check(t, &discoveryDetail{item: item, player: player}) })
	t.Run("image", func(t *testing.T) {
		item.Type = 2
		check(t, &discoveryDetail{item: item, image: gfx.Bitmap{Width: 1, Height: 1, Stride: 4, Pix: []byte{20, 40, 80, 255}, ID: bitmapID.Add(1)}})
	})
}

func TestOnlineCardAndRankActions(t *testing.T) {
	for _, tc := range []struct {
		name          string
		rank          int
		width, height float32
	}{
		{"grid", 0, 140, 0}, {"hero", 0, 580, 0}, {"rank leader", 1, 280, 158}, {"rank strip", 2, 280, 25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := workspaceTestGallery(t)
			item := OnlineItem{ID: "42", Title: "测试壁纸", Type: 1}
			page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
				ui.Column(c).Fill().Pad(12).Children(func() {
					if tc.rank > 0 {
						g.rankCoverCard(c, item, tc.rank, tc.width, tc.height, tc.rank == 1)
					} else {
						g.onlineCard(c, item, tc.width)
					}
				})
			}})
			driver, err := app.NewDriver(ui.Configure(page, app.Config{Width: 740, Height: 540, Invalidator: &g.wake}), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer driver.Close()
			label := "预览 " + item.Title
			if tc.rank > 0 {
				label = item.Title
			}
			var card, button gfx.Rect
			for _, hit := range driver.Snapshot().Hits {
				if hit.Label == label && !hit.IsLabel {
					card = hit.Bounds
				}
				if hit.Label == desktopPreviewLabel && !hit.IsLabel {
					button = hit.Bounds
				}
			}
			if card.Width == 0 || button.Height < 19 || button.X <= card.X || button.Y < card.Y || button.X+button.Width > card.X+card.Width || button.Y+button.Height > card.Y+card.Height {
				t.Fatalf("preview outside card: card=%+v preview=%+v", card, button)
			}
			if tc.rank == 2 && button.Width >= 70 {
				t.Fatalf("rank strip needs compact button: %+v", button)
			}
			if desktopPreviewLabel == "桌面预览" {
				// 网络等待让测试停在准备阶段，无需改变本机桌面。
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
				defer server.Close()
				g.application = &app.Application{}
				g.downloads = NewDownloadManager(&OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}, t.TempDir(), t.TempDir())
				defer g.cancelDesktopPreview()
			}
			clickGalleryControl(t, driver, desktopPreviewLabel, gfx.PointerButtonPrimary)
			if g.detailPage != nil || g.intent != 0 || (desktopPreviewLabel == "桌面预览" && g.desktopTrial == nil) {
				t.Fatal("preview did not use its own action")
			}
			g.cancelDesktopPreview()
			g.downloads = nil
			clickGalleryControl(t, driver, label, gfx.PointerButtonSecondary)
			var menu []string
			for _, hit := range driver.Snapshot().Hits {
				if hit.Role == gfx.RoleMenuItem && !hit.IsLabel {
					menu = append(menu, hit.Label)
				}
			}
			want := []string{"预览"}
			if tc.rank > 0 {
				if len(menu) != 0 {
					t.Fatalf("unexpected rank context menu: %q", menu)
				}
				if tc.rank == 1 {
					clickGalleryControl(t, driver, "设为壁纸", gfx.PointerButtonPrimary)
					if g.intent == 0 || g.detailPage != nil {
						t.Fatal("rank apply did not use its own action")
					}
				}
				clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
				if g.detailPage == nil || g.detailPage.item.ID != item.ID {
					t.Fatal("rank card did not open its detail page")
				}
				return
			}
			if desktopPreviewLabel != "预览" {
				want = append(want, desktopPreviewLabel)
			}
			want = append(want, "设为动态壁纸", "加入收藏", "下载", "详情")
			if !slices.Equal(menu, want) {
				t.Fatalf("context menu = %q, want %q", menu, want)
			}
			clickGalleryControl(t, driver, "详情", gfx.PointerButtonPrimary)
			if g.infoDialog == nil || g.infoDialog.data.ID != item.ID || g.detailPage != nil {
				t.Fatal("details did not open the source item's information dialog")
			}
			g.closeWallpaperInfo()
		})
	}
}
