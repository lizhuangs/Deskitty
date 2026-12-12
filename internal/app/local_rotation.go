package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vivaui/viva/ui"
)

type rotationEditor struct {
	folders  bool
	paths    []string
	selected map[string]bool
	checks   map[string]*bool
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

func (e *rotationEditor) begin(l *localLibrary, p wallpaperPreferences, folders, grid bool) {
	*e = rotationEditor{folders: folders, selected: make(map[string]bool), checks: make(map[string]*bool)}
	if folders {
		for _, dir := range l.Settings().Directories {
			e.paths = append(e.paths, dir.Path)
		}
	} else if !grid {
		for _, pic := range l.indexedPictures("", nil) {
			e.paths = append(e.paths, pic.path)
		}
	}
	if p.Selection != nil && p.Selection.Folders == folders {
		for _, path := range p.Selection.Paths {
			e.selected[path] = true
		}
	}
	for _, path := range e.paths {
		checked := e.selected[path]
		e.checks[path] = &checked
	}
	if folders || !grid {
		for path := range e.selected {
			if e.checks[path] == nil {
				e.paths = append(e.paths, path)
				checked := true
				e.checks[path] = &checked
			}
		}
	}
}

func (e *rotationEditor) buttons(c ui.C, l *localLibrary, p wallpaperPreferences, grid bool) {
	if ui.Button(c, tr("选择文件夹")).Outline().Clicked() {
		e.begin(l, p, true, grid)
	}
	if ui.Button(c, tr("选择壁纸")).Outline().Clicked() {
		e.begin(l, p, false, grid)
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
	if e.selected == nil {
		return
	}
	if e.folders || !grid {
		ui.List(c, &e.list, len(e.paths), func(row ui.ListRow) {
			path := e.paths[row.Index]
			row.Element.Children(func() {
				if ui.Checkbox(row.C.Key(path), e.checks[path], path).Tooltip(path).Clicked() {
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

func (g *gallery) rotateSelection(sel *rotationSelection) {
	t := g.tray
	p := t.schedule.preferences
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
