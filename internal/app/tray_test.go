package app

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

func TestSettingsSaveFitsAtMinimumHeight(t *testing.T) {
	tray := &desktopTray{palette: windowTheme("graphite").palette()}
	config := app.Config{Width: 440, Height: 360, Title: "Deskitty — 设置"}
	configureWindowAppearance(&config, &tray.palette)
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage(config.Title)), config), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "保存" {
			if hit.Bounds.Y < windowTitlebarHeight || hit.Bounds.Y+hit.Bounds.Height > float32(config.Height)-12 {
				t.Fatalf("save button outside padded footer: %+v", hit.Bounds)
			}
			return
		}
	}
	t.Fatal("save button missing from the compact settings window")
}
