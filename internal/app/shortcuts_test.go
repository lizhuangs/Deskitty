package app

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestShortcutSettings(t *testing.T) {
	dir := t.TempDir()
	lib, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := workspaceTestGallery(t)
	g.library = lib
	g.tab = 1
	g.openDiscoveryDetail(OnlineItem{ID: "first", Type: 2})
	g.openDiscoveryDetail(OnlineItem{ID: "second", Type: 2})
	main := workspaceTestDriver(t, g)
	if ok, err := main.ShortcutChord(ui.Ctrl, 'd'); err != nil || !ok || g.downloadsState["second"].message != tr("下载服务不可用") {
		t.Fatalf("Ctrl+D: %v %v %v", ok, err, g.downloadsState)
	}
	if err := main.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if g.detailPage == nil || g.detailPage.item.ID != "first" {
		t.Fatal("Esc did not pop one detail")
	}
	tray := &desktopTray{gallery: g, palette: windowTheme("light").palette()}
	d, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 680, Height: 540}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	clickGalleryControl(t, d, tr("快捷键"), gfx.PointerButtonPrimary)
	clickGalleryControl(t, d, "Esc", gfx.PointerButtonPrimary)
	if ok, err := d.ShortcutChord(ui.Ctrl, 'd'); err != nil || !ok {
		t.Fatalf("Ctrl+D: %v %v", ok, err)
	}
	if lib.Settings().Shortcuts != (shortcutBindings{}) {
		t.Fatal("duplicate persisted")
	}
	if ok, err := d.ShortcutChord(ui.Ctrl, 'b'); err != nil || !ok {
		t.Fatalf("Ctrl+B: %v %v", ok, err)
	}
	reopened, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Settings().Shortcuts[shortcutBack]; got != "Ctrl+B" {
		t.Fatalf("saved %q", got)
	}
	if err := main.Pump(); err != nil {
		t.Fatal(err)
	}
	if err := main.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if g.detailPage == nil {
		t.Fatal("old binding still active")
	}
	if ok, err := main.ShortcutChord(ui.Ctrl, 'b'); err != nil || !ok || g.detailPage != nil {
		t.Fatalf("Ctrl+B: %v %v", ok, err)
	}
	clickGalleryControl(t, d, tr("恢复默认快捷键"), gfx.PointerButtonPrimary)
	if lib.Settings().Shortcuts != defaultShortcuts || g.shortcuts != defaultShortcuts {
		t.Fatal("reset failed")
	}
}
