package app

import (
	"fmt"
	"maps"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vivaui/viva/ui"
)

type rotationEditor struct {
	folders  bool
	paths    []string
	selected map[string]bool
	loading  <-chan rotationEditor
	list     ui.ListState
}

func rotationSummary(p wallpaperPreferences) string {
	if p.Selection == nil {
		return tr("全部目录")
	}
	if !p.Selection.Folders {
		return fmt.Sprintf(tr("已选 %d 张壁纸"), len(p.Selection.Paths))
	}
	names := make([]string, 0, len(p.Selection.Paths))
	for _, path := range p.Selection.Paths {
		names = append(names, filepath.Base(path))
	}
	return strings.Join(names, ", ")
}

func newRotationEditor(l *localLibrary, p wallpaperPreferences, folders, grid bool) rotationEditor {
	e := rotationEditor{folders: folders, selected: make(map[string]bool)}
	if p.Selection != nil && p.Selection.Folders == folders {
		for _, path := range p.Selection.Paths {
			e.selected[path] = true
		}
	}
	if !folders && grid {
		return e
	}
	if folders {
		for _, dir := range l.Settings().Directories {
			e.paths = append(e.paths, dir.Path)
		}
	} else {
		pictures := l.indexedPictures("", nil, nil)
		e.paths = make([]string, 0, len(pictures))
		for _, pic := range pictures {
			e.paths = append(e.paths, pic.path)
		}
	}
	// 保留已从索引消失的选项，允许用户取消勾选。
	if len(e.selected) > 0 {
		missing := maps.Clone(e.selected)
		for _, path := range e.paths {
			delete(missing, path)
		}
		for path := range missing {
			e.paths = append(e.paths, path)
		}
	}
	return e
}

func (e *rotationEditor) buttons(c ui.C, t *desktopTray, p wallpaperPreferences, grid bool) {
	l := t.gallery.library
	if ui.Button(c, tr("选择文件夹")).Outline().Clicked() {
		*e = newRotationEditor(l, p, true, grid)
	}
	if ui.Button(c, tr("选择壁纸")).Outline().Disabled(e.loading != nil).Clicked() {
		if grid {
			*e = newRotationEditor(l, p, false, true)
			return
		}
		// 每次打开使用独立通道，取消或切换模式后旧结果自动失效。
		ready := make(chan rotationEditor, 1)
		*e = rotationEditor{loading: ready}
		go func() {
			ready <- newRotationEditor(l, p, false, false)
			t.settingsWake.Invalidate()
		}()
	}
}

func (e *rotationEditor) toggle(path string) {
	if e.selected[path] {
		delete(e.selected, path)
	} else {
		e.selected[path] = true
	}
}

func (e *rotationEditor) view(c ui.C, grid bool, apply func(*rotationSelection)) {
	if e.loading != nil {
		select {
		case loaded := <-e.loading:
			*e = loaded
		default:
			ui.Text(c, tr("正在加载…"))
			if ui.Button(c, tr("取消")).Ghost().Clicked() {
				*e = rotationEditor{}
			}
			return
		}
	}
	if e.selected == nil {
		return
	}
	if e.folders || !grid {
		ui.List(c, &e.list, len(e.paths), func(row ui.ListRow) {
			path := e.paths[row.Index]
			row.Element.Children(func() {
				checked := e.selected[path]
				if ui.Checkbox(row.C.Key(path), &checked, path).Tooltip(path).Clicked() {
					e.toggle(path)
				}
			})
		}).Height(float32(min(150, 38*len(e.paths)))).FillWidth()
	}
	ui.Row(c).Gap(6).Children(func() {
		label := fmt.Sprintf(tr("使用所选项（%d）"), len(e.selected))
		if ui.Button(c, label).Disabled(len(e.selected) == 0).Clicked() {
			sel := &rotationSelection{Folders: e.folders}
			for path := range e.selected {
				sel.Paths = append(sel.Paths, path)
			}
			sort.Strings(sel.Paths)
			*e = rotationEditor{}
			apply(sel)
		}
		if ui.Button(c, tr("取消")).Ghost().Clicked() {
			*e = rotationEditor{}
		}
	})
}

func (p *wallpaperPreferences) selectLocalRotation(sel *rotationSelection) {
	p.Source, p.Selection = sourceLocal, sel
	if sel.Folders {
		if !p.Static && !p.Dynamic {
			p.Static, p.Dynamic = true, true
		}
	} else {
		for _, path := range sel.Paths {
			if strings.EqualFold(filepath.Ext(path), ".mp4") {
				p.Dynamic = true
			} else {
				p.Static = true
			}
		}
	}
}

func (g *gallery) rotateSelection(sel *rotationSelection) {
	t := g.tray
	p := t.schedule.preferences
	p.selectLocalRotation(sel)
	if p.Interval == "" || p.Interval == "startup" {
		p.Interval = "30m"
	}
	if err := t.saveWallpaper(p); err != nil {
		g.status = tr("设置未生效：") + err.Error()
		return
	}
	g.rotationEditor = rotationEditor{}
	g.directoryPickerOpen = false
	g.status = ""
	t.schedule.switchNow(g)
}

func (g *gallery) folderRotationMenu(c ui.C, button ui.Box, path string) {
	if g.tray == nil {
		return
	}
	ui.ContextMenu(c, button, func(menu *ui.MenuItems) {
		if menu.Item(tr("用此文件夹轮换")).Clicked() {
			g.rotateSelection(&rotationSelection{Folders: true, Paths: []string{path}})
		}
	})
}
