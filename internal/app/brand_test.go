package app

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestBrandAssets(t *testing.T) {
	if len(logoIDs) != 14 || knownLogo("obsolete") != defaultLogo {
		t.Fatal("invalid logo catalogue")
	}
	seen := make(map[string]bool)
	for _, id := range logoIDs {
		art := logoArt(id)
		if art.window.Size != 256 || len(art.window.RGBA) != 256*256*4 {
			t.Fatalf("invalid running window icon %s", id)
		}
		if knownLogo(id) != id || seen[id] || art.bitmap.Width != 256 || art.bitmap.Height != 256 || len(art.tray.RGBA) != 32*32*4 {
			t.Fatalf("invalid logo %s", id)
		}
		seen[id] = true
	}
}

func TestAboutLogoSelection(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	library, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	tray := &desktopTray{palette: windowTheme("light").palette(), update: releaseUpdate{message: "已是最新版"}, gallery: &gallery{workspaceState: workspaceState{library: library}}}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 680, Height: 540}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	clickGalleryControl(t, driver, "关于", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "应用图标", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "午睡猫 · 薄荷绿", gfx.PointerButtonPrimary)
	reopened, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if tray.logo != "02-A" || reopened.Settings().Logo != tray.logo {
		t.Fatalf("selection was not saved: %q", tray.logo)
	}
}
