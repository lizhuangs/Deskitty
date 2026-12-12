package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func rotationTestGallery(t *testing.T) *gallery {
	t.Helper()
	l, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	g := workspaceTestGallery(t)
	g.library = l
	g.tray = &desktopTray{gallery: g}
	return g
}

func TestLocalRotationFailureAdvancesRound(t *testing.T) {
	g := rotationTestGallery(t)
	driver := workspaceTestDriver(t, g)
	s := &g.tray.schedule
	s.preferences = wallpaperPreferences{Source: sourceLocal, Static: true}
	root := t.TempDir()
	good, bad := filepath.Join(root, "good.png"), filepath.Join(root, "bad.png")
	for _, path := range []string{good, bad} {
		writeLibraryTestPNG(t, path)
		if err := g.library.RegisterFile(path); err != nil {
			t.Fatal(err)
		}
	}
	good, bad = libraryTestPath(t, good), libraryTestPath(t, bad)
	g.active = "previous.png"
	s.remaining = map[string]bool{"local:" + bad: true}
	g.apply = func(path string) error {
		if path == bad {
			return errors.New("cannot apply wallpaper")
		}
		return nil
	}
	rotate := func() {
		// 显式触发轮换，避免锁屏或无交互桌面跳过失败处理路径。
		s.rotate(g, true)
		waitWorkspace(t, driver, func() bool { return !s.busy && !g.applying })
	}
	rotate()
	if len(s.remaining) != 0 || g.active != "previous.png" || g.status == "" {
		t.Fatalf("failed attempt: remaining %v, active %q, status %q", s.remaining, g.active, g.status)
	}
	// 下一轮即使再次遇到坏文件，也必须能继续应用正常壁纸。
	rotate()
	rotate()
	if g.active != good || len(g.history.entries) != 1 {
		t.Fatalf("rotation stalled: active %q, history %v", g.active, g.history.entries)
	}
}

func TestLocalRotationTypes(t *testing.T) {
	for _, tt := range []struct {
		name                                     string
		paths                                    []string
		static, dynamic, wantStatic, wantDynamic bool
	}{
		{"static folder", nil, true, false, true, false},
		{"dynamic folder", nil, false, true, false, true},
		{"unset folder", nil, false, false, true, true},
		{"photo", []string{"a.png"}, true, false, true, false},
		{"video", []string{"B.MP4"}, false, true, false, true},
		{"enable video", []string{"B.MP4"}, true, false, true, true},
		{"enable photo", []string{"a.png"}, false, true, true, true},
		{"mixed", []string{"a.png", "B.MP4"}, true, false, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := rotationTestGallery(t)
			g.applying = true
			g.tray.schedule.preferences = wallpaperPreferences{Static: tt.static, Dynamic: tt.dynamic}
			sel := &rotationSelection{Paths: tt.paths}
			if tt.paths == nil {
				sel.Folders, sel.Paths = true, []string{"folder"}
			}
			g.rotateSelection(sel)
			p := g.library.Settings().Wallpaper
			if p.Static != tt.wantStatic || p.Dynamic != tt.wantDynamic || p.Source != sourceLocal {
				t.Fatalf("saved preferences: %+v", p)
			}
		})
	}
}

func TestLocalRotationWhileApplying(t *testing.T) {
	g := rotationTestGallery(t)
	driver := workspaceTestDriver(t, g)
	g.apply = func(string) error { return nil }
	// 驱动首次处理完成回调之前，连续提交两次选择。
	g.requestSet("initial.png", false, g.intent)
	root := t.TempDir()
	var latest string
	for _, name := range []string{"first.png", "latest.png"} {
		path := filepath.Join(root, name)
		writeLibraryTestPNG(t, path)
		if err := g.library.RegisterFile(path); err != nil {
			t.Fatal(err)
		}
		latest = libraryTestPath(t, path)
		g.rotateSelection(&rotationSelection{Paths: []string{latest}})
	}
	waitWorkspace(t, driver, func() bool { return !g.tray.schedule.busy && !g.applying })
	if g.active != latest || len(g.history.entries) != 1 {
		t.Fatalf("expected only latest selection, active %q, history %v", g.active, g.history.entries)
	}
}

func TestLocalRotationSupersededByManualApply(t *testing.T) {
	g := rotationTestGallery(t)
	driver := workspaceTestDriver(t, g)
	g.apply = func(string) error { return nil }
	g.requestSet("initial.png", false, g.intent)
	g.rotateSelection(&rotationSelection{Folders: true, Paths: []string{"folder"}})
	g.startLocalWallpaper("manual.png", false)
	s := &g.tray.schedule
	waitWorkspace(t, driver, func() bool { return !s.busy && !g.applying })
	if g.active != "manual.png" || s.pendingIntent != 0 || s.stopTimer == nil {
		t.Fatalf("active %q, pending %d, timer armed %t", g.active, s.pendingIntent, s.stopTimer != nil)
	}
}

func rotationSettingsDriver(t *testing.T, tray *desktopTray) *app.Driver {
	t.Helper()
	tray.palette = windowTheme("light").palette()
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(tray.settingsPage("设置")), app.Config{
		Width: 820, Height: 720, Invalidator: &tray.settingsWake,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	return driver
}

func TestSettingsManualRotationTypes(t *testing.T) {
	g := rotationTestGallery(t)
	g.tray.schedule.preferences = wallpaperPreferences{Source: sourceLocal, Static: true}
	p := g.tray.schedule.preferences
	p.selectLocalRotation(&rotationSelection{Paths: []string{"movie.MP4"}})
	if err := g.tray.saveWallpaper(p); err != nil {
		t.Fatal(err)
	}
	driver := rotationSettingsDriver(t, g.tray)
	click := func(label string) { clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary) }
	click(tr("静态壁纸"))
	p = g.library.Settings().Wallpaper
	if p.Static || !p.Dynamic || p.Interval != "" {
		t.Fatalf("cannot change manual rotation types: %+v", p)
	}
	click(tr("在线"))
	click(tr("包含在线收藏"))
	if p := g.library.Settings().Wallpaper; !p.Favorites || p.Source != sourceOnline || p.Interval != "" {
		t.Fatalf("cannot change manual rotation favorites: %+v", p)
	}
}

func TestLocalRotationDoesNotRescanUnrelatedFolders(t *testing.T) {
	g := rotationTestGallery(t)
	driver := workspaceTestDriver(t, g)
	g.apply = func(string) error { return nil }
	root := t.TempDir()
	path := filepath.Join(root, "selected.png")
	writeLibraryTestPNG(t, path)
	g.library.entries[root] = []libraryEntry{{Path: path}}
	g.library.entries["other"] = []libraryEntry{{Path: filepath.Join(root, "unrelated.png")}}
	g.rotateSelection(&rotationSelection{Folders: true, Paths: []string{root}})
	waitWorkspace(t, driver, func() bool { return !g.tray.schedule.busy && !g.applying })
	if g.active != path || len(g.library.indexedPictures("other", nil, nil)) != 1 {
		t.Fatalf("rotation failed or scanned unrelated files, active %q", g.active)
	}
	g.rotateSelection(&rotationSelection{Paths: []string{path}})
	waitWorkspace(t, driver, func() bool { return !g.tray.schedule.busy && !g.applying })
	if len(g.library.indexedPictures("other", nil, nil)) != 1 {
		t.Fatal("individual wallpaper selection scanned unrelated files")
	}
	if got := g.library.snapshotSelection("", map[string]bool{}); len(got) != 0 {
		t.Fatalf("empty selection returned %v", got)
	}
	if got := g.library.snapshotSelection("", map[string]bool{filepath.Join(root, "unrelated.png"): true}); len(got) != 0 || len(g.library.indexedPictures("other", nil, nil)) != 0 {
		t.Fatal("missing selected file was not pruned")
	}
}

func TestRotationPickerRetainsMissingSelection(t *testing.T) {
	p := wallpaperPreferences{Selection: &rotationSelection{Paths: []string{"one.png", "missing.png"}}}
	editor := newRotationEditor(nil, p, false)
	editor.toggle("missing.png")
	if len(editor.selected) != 1 || !editor.selected["one.png"] || len(p.Selection.Paths) != 2 {
		t.Fatalf("removing stale selection changed other choices: %v", editor.selected)
	}
}

func TestLocalRotationFilteredSelection(t *testing.T) {
	g := rotationTestGallery(t)
	g.filter = 1
	g.pictures = []picture{{path: "video.mp4", isVideo: true}}
	for i := range 100 {
		g.pictures = append(g.pictures, picture{path: fmt.Sprintf("%d.png", i)})
	}
	g.rotationEditor = newRotationEditor(g.library, wallpaperPreferences{}, false)
	selected := g.rotationEditor.selected
	selected["elsewhere.png"], selected["video.mp4"] = true, true
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, tr("全选"), gfx.PointerButtonPrimary)
	if len(selected) != 102 {
		t.Fatalf("selection missed offscreen items: %d", len(selected))
	}
	clickGalleryControl(t, driver, tr("取消全选"), gfx.PointerButtonPrimary)
	if len(selected) != 2 || !selected["elsewhere.png"] || !selected["video.mp4"] {
		t.Fatalf("filtered selection changed unrelated choices: %v", selected)
	}
}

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
			tray := &desktopTray{gallery: g}
			g.tray = tray
			main := workspaceTestDriver(t, g)
			settings := rotationSettingsDriver(t, tray)
			click := func(driver *app.Driver, label string) {
				t.Helper()
				clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
			}
			g.gridPrefs.Normal = 5
			click(main, tr("显示 ▾"))
			click(main, tr("卡片大小"))
			if err := main.Paint(); err != nil {
				t.Fatal(err)
			}
			if g.gridPrefs.Normal != 3 || g.gridPositions[&g.localList].layout.columns != 3 {
				t.Fatalf("local slider did not update columns: %+v", g.gridPrefs)
			}
			click(main, tr("显示 ▾"))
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
			click(main, tr("全选"))
			if len(g.rotationEditor.selected) != len(files) {
				t.Fatal("select all missed wallpapers")
			}
			click(main, tr("取消全选"))
			if len(g.rotationEditor.selected) != 0 {
				t.Fatal("deselect all retained wallpapers")
			}
			for _, name := range []string{"0.png", "2.png"} {
				click(main, tr("选择壁纸")+" "+name)
			}
			click(main, fmt.Sprintf(tr("使用所选项（%d）"), 2))
			if err := settings.Paint(); err != nil {
				t.Fatal(err)
			}
			for _, hit := range settings.Snapshot().Hits {
				if hit.Label == tr("选择壁纸") || slices.Contains(files, hit.Label) {
					t.Fatalf("settings exposed wallpaper picker: %q", hit.Label)
				}
			}
			want := fmt.Sprintf(tr("已选 %d 张壁纸，可在首页的本地目录中更改。"), 2)
			found := false
			for _, run := range settings.Snapshot().Texts {
				if run.Value == want {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing selection summary %q", want)
			}
			click(main, tr("选择壁纸"))
			click(main, tr("清空选择"))
			click(main, tr("选择壁纸")+" 2.png")
			click(main, fmt.Sprintf(tr("使用所选项（%d）"), 1))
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
