//go:build !darwin || vivahead

package app

import (
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/ui"
)

func TestSettingsPageLayouts(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, lang := range []string{"zh-Hans", "en", "zh-Hant", "ja", "ko"} {
		setLanguage(lang)
		for _, tab := range []string{"壁纸切换", "下载目录", "主题", "语言", "快捷键", "诊断", "高级", "关于"} {
			for _, width := range []int{580, 800} {
				height := 620
				theme := windowTheme("light")
				if width == 580 {
					height = 360
					theme = "blueprint"
				}
				g := workspaceTestGallery(t)
				g.downloads = &DownloadManager{DownloadDir: "C:/Users/Example/Pictures/Deskitty/Wallpapers"}
				tray := &desktopTray{gallery: g, theme: theme, palette: theme.palette(), settingsTab: tab, version: "1.0.0", update: releaseUpdate{message: tr("已是最新版")}}
				s, err := headless.Open(ui.Configure(ui.NewPage(tray.settingsPage("Deskitty — 设置")), app.Config{Width: width, Height: height}), nil, headless.Options{Scale: 1})
				if err != nil {
					t.Fatal(err)
				}
				if (tab == "壁纸切换" || tab == "关于") && width == 580 {
					if err := s.Driver().Scroll(gfx.ScrollEvent{X: 450, Y: 280, DeltaY: 280, Precise: true}); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := s.Image(); err != nil {
					t.Fatal(err)
				}
				picker := false
				for _, hit := range s.Snapshot().Hits {
					if hit.Label == tr("应用图标") && !hit.IsLabel && hit.Bounds.Y+hit.Bounds.Height <= float32(height)+1 {
						picker = true
					}
					if !hit.IsLabel && hit.Bounds.X+hit.Bounds.Width > float32(width)+1 {
						t.Errorf("%s %s %d: control %q exceeds window: %v", lang, tab, width, hit.Label, hit.Bounds)
					}
				}
				if tab == "关于" && !picker {
					t.Errorf("%s %d: logo picker unavailable", lang, width)
				}
				s.Close()
			}
		}
	}
}

func TestSettingsThemeHoverKeepsSelection(t *testing.T) {
	tray := &desktopTray{gallery: workspaceTestGallery(t), theme: "light", palette: windowTheme("light").palette(), settingsTab: "主题"}
	s, err := headless.Open(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 800, Height: 620}), nil, headless.Options{Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	bounds := func() gfx.Rect {
		t.Helper()
		for _, hit := range s.Snapshot().Hits {
			if hit.Label == windowTheme("dark").label() && hit.Role == gfx.RoleButton && !hit.IsLabel {
				return hit.Bounds
			}
		}
		t.Fatal("missing dark theme button")
		return gfx.Rect{}
	}
	b := bounds()
	sample := func() [3]uint8 {
		t.Helper()
		frame, err := s.Image()
		if err != nil {
			t.Fatal(err)
		}
		pixel := frame.RGBAAt(int(b.X+b.Width/2), int(b.Y+b.Height-6))
		return [3]uint8{pixel.R, pixel.G, pixel.B}
	}
	before := sample()
	if err := s.Move(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
		t.Fatal(err)
	}
	if err := s.Advance(time.Second); err != nil {
		t.Fatal(err)
	}
	if sample() == before || bounds() != b || tray.theme != "light" {
		t.Fatal("hover should only change card styling")
	}
	if err := s.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
		t.Fatal(err)
	}
	if tray.theme != "dark" || bounds() != b {
		t.Fatal("selection changed preview layout")
	}
}
