package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func TestLocalRotationWindows(t *testing.T) {
	old := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(old) })
	for _, lang := range languageChoices[1:] {
		t.Run(lang, func(t *testing.T) {
			setLanguage(lang)
			config, root := t.TempDir(), t.TempDir()
			l, err := openLocalLibrary(config, nil)
			if err != nil {
				t.Fatal(err)
			}
			var folders, files []string
			for i, name := range []string{"nature", "city", "space"} {
				dir := filepath.Join(root, name)
				file := filepath.Join(dir, fmt.Sprintf("%d.png", i))
				writeLibraryTestPNG(t, file)
				if err := l.SelectDirectory(dir); err != nil {
					t.Fatal(err)
				}
				dir, _ = canonicalLibraryPath(dir)
				file, _ = canonicalLibraryPath(file)
				folders = append(folders, dir)
				files = append(files, file)
			}
			awaitLibraryCount(t, l, len(files))
			g := workspaceTestGallery(t)
			g.library = l
			g.syncLocal()
			tray := &desktopTray{gallery: g, palette: windowTheme("light").palette()}
			g.tray = tray
			main := workspaceTestDriver(t, g)
			settings, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{Width: 820, Height: 720}), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(settings.Close)
			click := func(driver *app.Driver, label string) {
				t.Helper()
				clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
			}
			click(main, tr("全部目录")+" (3) ▾")
			clickGalleryControl(t, main, "nature", gfx.PointerButtonSecondary)
			click(main, tr("用此文件夹轮换"))
			p := tray.schedule.preferences
			if p.Selection == nil || !slices.Equal(p.Selection.Paths, folders[:1]) || p.Interval != "30m" {
				t.Fatal("folder shortcut did not configure rotation")
			}
			if err := settings.Paint(); err != nil {
				t.Fatal(err)
			}
			click(settings, tr("选择文件夹"))
			click(settings, folders[1])
			click(settings, fmt.Sprintf(tr("使用所选项（%d）"), 2))
			p = tray.schedule.preferences
			if len(p.libraryCandidates(l)) != 2 || !slices.Contains(p.Selection.Paths, folders[0]) || !slices.Contains(p.Selection.Paths, folders[1]) {
				t.Fatalf("folder choice = %+v", p.Selection)
			}
			click(main, tr("选择壁纸"))
			for _, name := range []string{"0.png", "2.png"} {
				click(main, tr("选择壁纸")+" "+name)
			}
			click(main, fmt.Sprintf(tr("使用所选项（%d）"), 2))
			if err := settings.Paint(); err != nil {
				t.Fatal(err)
			}
			click(settings, tr("选择壁纸"))
			click(settings, files[0])
			click(settings, fmt.Sprintf(tr("使用所选项（%d）"), 1))
			reopened, err := openLocalLibrary(config, nil)
			if err != nil {
				t.Fatal(err)
			}
			p = reopened.Settings().Wallpaper
			items := p.libraryCandidates(reopened)
			if p.Selection == nil || p.Selection.Folders || !slices.Equal(p.Selection.Paths, files[2:]) || len(items) != 1 || items[0].path != files[2] {
				t.Fatalf("restored selection %v, candidates %v", p.Selection, items)
			}
			click(main, tr("选择文件夹"))
			click(main, folders[0])
			click(main, tr("取消"))
			if !slices.Equal(tray.schedule.preferences.Selection.Paths, files[2:]) {
				t.Fatal("cancel changed the active rotation")
			}
			p.Interval = ""
			if p.rotationSources(true) != p {
				t.Fatal("manual rotation lost the selected file")
			}
			if err := reopened.ForgetFile(files[2]); err != nil {
				t.Fatal(err)
			}
			if items := p.libraryCandidates(reopened); len(items) != 0 {
				t.Fatalf("missing selection fell back to unrelated wallpapers %v", items)
			}
		})
	}
}
