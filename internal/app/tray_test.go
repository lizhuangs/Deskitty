package app

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestSettingsLanguagePicker(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	setLanguage("zh-Hans")
	library, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	tray := &desktopTray{gallery: &gallery{}, palette: windowTheme("light").palette()}
	tray.gallery.library = library
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 680, Height: 540}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	clickGalleryControl(t, driver, "语言", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "한국어", gfx.PointerButtonPrimary)
	if got := library.Settings().Language; got != "ko" {
		t.Fatalf("language selection persisted as %q", got)
	}
	clickGalleryControl(t, driver, "테마", gfx.PointerButtonPrimary)
}

func TestSettingsSidebarFitsAllLanguages(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, tag := range languageChoices[1:] {
		t.Run(tag, func(t *testing.T) {
			setLanguage(tag)
			tray := &desktopTray{palette: windowTheme("light").palette(), settingsTab: "语言"}
			driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 580, Height: 360}), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(driver.Close)
			snapshot := driver.Snapshot()
			visible := false
			for _, hit := range snapshot.Hits {
				if hit.Label == "English" && hit.Bounds.Width > 0 && hit.Bounds.X+hit.Bounds.Width <= 580 {
					visible = true
					break
				}
			}
			if !visible {
				t.Fatal("language options outside the window")
			}
			for _, key := range []string{"壁纸切换", "下载目录", "主题", "语言", "快捷键", "诊断", "高级", "关于"} {
				label := tr(key)
				var width float32
				for _, hit := range snapshot.Hits {
					if hit.Label == label && hit.Role == gfx.RoleButton {
						width = hit.Bounds.Width
						if hit.Bounds.Y+hit.Bounds.Height > 360 {
							t.Errorf("%q extends below the window: %+v", label, hit.Bounds)
						}
						break
					}
				}
				found := false
				for i, run := range snapshot.Texts {
					if run.Value == label {
						found = true
						if snapshot.TextWidths[i]+12 > width {
							t.Errorf("%q needs %.1f px plus padding in a %.1f px button", label, snapshot.TextWidths[i], width)
						}
						break
					}
				}
				if !found {
					t.Errorf("sidebar label %q is missing or truncated", label)
				}
			}
		})
	}
}

func TestAboutLongReleaseNotesScrollbar(t *testing.T) {
	tray := &desktopTray{palette: windowTheme("graphite").palette(), update: releaseUpdate{
		message: "发现新版本", tag: "v0.0.3", notes: strings.Repeat("一项更新说明。\n", 200),
	}}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 580, Height: 360}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	buttonWidth := func() float32 {
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == "主题" {
				return hit.Bounds.Width
			}
		}
		t.Fatal("missing theme button")
		return 0
	}
	before := buttonWidth()
	clickGalleryControl(t, driver, "关于", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "更新说明", gfx.PointerButtonPrimary)
	if after := buttonWidth(); after != before {
		t.Fatalf("sidebar width changed from %v to %v", before, after)
	}
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "更新说明滚动条" && hit.Bounds.Height > 0 {
			return
		}
	}
	t.Fatal("long release notes have no scrollbar")
}

func TestAboutProjectLinks(t *testing.T) {
	tray := &desktopTray{settingsTab: "关于"}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 580, Height: 360}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	for label, target := range map[string]string{
		"项目首页": "https://github.com/lizhuangs/Deskitty",
		"下载地址": "https://github.com/lizhuangs/Deskitty/releases",
	} {
		clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
		if got, ok := driver.LastOpenedURL(); !ok || got != target {
			t.Fatalf("%s opened %q, want %q", label, got, target)
		}
	}
}

func TestAboutFallbackActions(t *testing.T) {
	old := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(old) })
	for _, language := range []string{"zh-Hans", "en", "zh-Hant", "ja", "ko"} {
		t.Run(language, func(t *testing.T) {
			setLanguage(language)
			const target = releasesURL + "/tag/v0.0.18"
			tray := &desktopTray{settingsTab: "关于", version: "0.0.17", update: releaseUpdate{
				tag: "v0.0.18", downloadPage: target, message: strings.Replace(tr("发现新版本 %s，可前往 GitHub Releases 下载。"), "%s", "v0.0.18", 1),
			}}
			driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 580, Height: 480}), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(driver.Close)
			for _, label := range []string{"更新说明", "点击下载"} {
				clickGalleryControl(t, driver, tr(label), gfx.PointerButtonPrimary)
				if got, ok := driver.LastOpenedURL(); !ok || got != target {
					t.Fatalf("%s opened %q", label, got)
				}
			}
			for _, item := range driver.Snapshot().Texts {
				if item.Value == tr("检查更新") {
					return
				}
			}
			t.Fatal("missing update check")
		})
	}
}

func TestAboutReleaseNotesTitleAndLink(t *testing.T) {
	const target = "https://github.com/lizhuangs/Deskitty/compare/v0.0.4...v0.0.5"
	tray := &desktopTray{update: releaseUpdate{message: "发现新版本", tag: "v0.0.5", notes: "## 功能更新\r\n\r\n[完整代码变更](" + target + ")"}}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 680, Height: 540}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	clickGalleryControl(t, driver, "关于", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "更新说明", gfx.PointerButtonPrimary)
	found := false
	for _, item := range driver.Snapshot().Texts {
		if strings.Contains(item.Value, "##") || strings.Contains(item.Value, target) {
			t.Fatal("unexpected Markdown source", item.Value)
		}
		if item.Value == "功能更新" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing heading")
	}
	clickGalleryControl(t, driver, "完整代码变更", gfx.PointerButtonPrimary)
	if got, ok := driver.LastOpenedURL(); !ok || got != target {
		t.Fatalf("opened %q", got)
	}
}

func TestSettingsThemePreviews(t *testing.T) {
	saved, err := openWindowState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tray := &desktopTray{gallery: &gallery{}, theme: "light", palette: windowTheme("light").palette(), saved: saved}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 680, Height: 540}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	clickGalleryControl(t, driver, "主题", gfx.PointerButtonPrimary)
	for _, theme := range windowThemes {
		// 按实际位置滚动，避免依赖主题排序和卡片高度。
		for range 10 {
			visible := false
			for _, hit := range driver.Snapshot().Hits {
				if hit.Label == theme.label() && !hit.IsLabel && hit.Bounds.Height >= 100 && hit.Bounds.Y >= windowTitlebarHeight && hit.Bounds.Y+hit.Bounds.Height <= 540 {
					visible = true
					break
				}
			}
			if visible {
				break
			}
			if err := driver.Scroll(gfx.ScrollEvent{X: 450, Y: 400, DeltaY: 180, Precise: true}); err != nil {
				t.Fatal(err)
			}
		}
		clickGalleryControl(t, driver, theme.label(), gfx.PointerButtonPrimary)
		if tray.theme != theme || tray.palette != theme.palette() {
			t.Fatalf("theme %s was not applied", theme)
		}
	}
	if saved.geometry.Theme != windowThemes[len(windowThemes)-1] {
		t.Fatal("last selected theme not recorded")
	}
}

func TestSettingsPageIncludesMemoryDiagnostics(t *testing.T) {
	for _, height := range []int{580, 900} {
		tray := &desktopTray{palette: windowTheme("graphite").palette()}
		config := app.Config{Width: 540, Height: height, Title: "Deskitty — 设置"}
		driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage(config.Title)), config), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(driver.Close)
		clickGalleryControl(t, driver, "诊断", gfx.PointerButtonPrimary)
		wanted := map[string]bool{"记录内存诊断日志": false, "清除诊断日志": false}
		if height == 580 {
			delete(wanted, "清除诊断日志")
		}
		for _, hit := range driver.Snapshot().Hits {
			if _, ok := wanted[hit.Label]; ok {
				wanted[hit.Label] = true
			}
		}
		for label, found := range wanted {
			if !found {
				t.Errorf("settings page at height %d missing %s", height, label)
			}
		}
	}
}

func TestSettingsHasNoSaveButton(t *testing.T) {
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
			t.Fatal("unexpected save button")
		}
	}
}

func TestSettingsTogglePauseWhenCovered(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, tag := range languageChoices[1:] {
		t.Run(tag, func(t *testing.T) {
			setLanguage(tag)
			dir := t.TempDir()
			library, err := openLocalLibrary(dir, nil)
			if err != nil {
				t.Fatal(err)
			}
			tray := &desktopTray{gallery: &gallery{workspaceState: workspaceState{library: library}}, palette: windowTheme("light").palette()}
			driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 680, Height: 540}), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(driver.Close)
			for _, keepPlaying := range []bool{true, false} {
				clickGalleryControl(t, driver, tr("全屏或最大化窗口遮住桌面时暂停动态壁纸"), gfx.PointerButtonPrimary)
				reopened, err := openLocalLibrary(dir, nil)
				if err != nil {
					t.Fatal(err)
				}
				if got := reopened.Settings().Wallpaper.KeepPlayingWhenCovered; got != keepPlaying {
					t.Fatalf("saved keep-playing preference = %t, want %t", got, keepPlaying)
				}
			}
		})
	}
}

func TestSettingsProxyAppliesOnBlur(t *testing.T) {
	library, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	tray := &desktopTray{palette: windowTheme("light").palette(), gallery: &gallery{workspaceState: workspaceState{library: library}}}
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 680, Height: 540}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	clickGalleryControl(t, driver, "高级", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "启用更新代理", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "代理地址", gfx.PointerButtonPrimary)
	const address = "http://127.0.0.1:7890"
	if err := driver.Type(address); err != nil {
		t.Fatal(err)
	}
	if library.Settings().UpdateProxy != "" {
		t.Fatal("proxy applied during editing")
	}
	if err := driver.Key(gfx.KeyTab, 0); err != nil {
		t.Fatal(err)
	}
	if tray.updateProxy() != address {
		t.Fatalf("proxy after blur: %q", tray.updateProxy())
	}
	clickGalleryControl(t, driver, "启用更新代理", gfx.PointerButtonPrimary)
	if !library.Settings().UpdateProxyDisabled || library.Settings().UpdateProxy != address {
		t.Fatal("disabling proxy must apply immediately and preserve the address")
	}
}

func TestAboutInstallerActions(t *testing.T) {
	old := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(old) })
	for _, language := range languageChoices[1:] {
		t.Run(language, func(t *testing.T) {
			setLanguage(language)
			const target = releasesURL + "/download/v0.1.1/Deskitty-0.1.1-linux-amd64.deb"
			tray := &desktopTray{settingsTab: "关于", version: "0.0.14", update: releaseUpdate{
				tag: "v0.1.1", downloadPage: releasesURL + "/tag/v0.1.1", asset: releaseAsset{URL: target},
				message: installerMessage("v0.1.1"),
			}}
			driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 580, Height: 480}), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer driver.Close()
			for _, hit := range driver.Snapshot().Hits {
				if hit.Label == tr("下载并安装更新") && hit.Role == gfx.RoleButton && hit.Bounds.Width > 0 &&
					hit.Bounds.X+hit.Bounds.Width <= 580 && hit.Bounds.Y+hit.Bounds.Height <= 480 {
					return
				}
			}
			t.Fatal("installer action outside the window")
		})
	}
}

func TestTrayRestart(t *testing.T) {
	old := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(old) })
	for _, language := range languageChoices[1:] {
		t.Run(language, func(t *testing.T) {
			setLanguage(language)
			tray := &desktopTray{gallery: &gallery{}}
			menu := tray.menu()
			for i, item := range menu {
				if item.Title != tr("重启") {
					continue
				}
				if item.Disabled || i+1 >= len(menu) || menu[i+1].Title != tr("检查更新") {
					t.Fatal("restart should be enabled immediately above check for updates")
				}
				item.OnSelect()
				if tray.restartPath == "" {
					t.Fatal("restart executable not selected")
				}
				return
			}
			t.Fatal("missing restart action")
		})
	}
}
