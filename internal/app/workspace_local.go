package app

import (
	"fmt"
	"path/filepath"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var addDirectoryIcon = gfx.Icon{
	ViewBox: 24, Stroke: 2, Cap: gfx.CapRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(5, 12), gfx.LineTo(19, 12),
		gfx.MoveTo(12, 5), gfx.LineTo(12, 19),
	},
}

func (g *gallery) syncLocal() {
	if g.library == nil {
		return
	}
	settings := g.library.Settings()
	g.directory = settings.LatestDirectory
	// 只读取内存索引。后台监听器会核验缺失文件并在事务完成后通知界面。
	g.pictures = g.library.indexedPictures(g.localScope, nil, nil)
	g.libraryStatus = g.library.Status()
	g.scanning = false
}

func (g *gallery) selectLocalDirectory(path string) {
	if g.library == nil {
		g.scan(path)
		return
	}
	g.scanning = true
	g.localScope = ""
	go func() {
		err := g.library.SelectDirectory(path)
		g.post(func() {
			g.scanning = false
			if err != nil {
				g.status = tr("目录读取失败：") + err.Error()
				return
			}
			g.status = ""
			g.syncLocal()
			g.persistPreferences()
		})
	}()
}

func (g *gallery) refreshLocal() {
	g.thumbFailed = make(map[string]bool)
	if g.library != nil {
		g.library.Refresh(g.localScope)
	} else if g.directory != "" {
		g.scan(g.directory)
	}
}

func (g *gallery) persistPreferences() {
	if g.library == nil {
		return
	}
	generation := g.prefsGeneration.Add(1)
	columns := g.gridPrefs
	tab, filter, size, ascending, scope := g.tab, g.filter, g.cardSize.Value, g.ascending, g.localScope
	go func() {
		err := g.library.UpdatePreferences(func(s *appSettings) {
			if generation != g.prefsGeneration.Load() {
				return
			}
			s.LastTab = tab
			s.Filter = filter
			s.CardSize = size
			s.GridColumns = columns
			s.Ascending = ascending
			s.LocalScope = scope
		})
		if err != nil {
			g.post(func() { g.status = tr("保存偏好失败：") + err.Error() })
		}
	}()
}

func (g *gallery) localToolbar(c ui.C) {
	ui.Row(c).FillWidth().Items(ui.Center).Gap(6).Children(func() {
		if g.library == nil {
			if ui.Button(c, tr("选择目录…")).Clicked() {
				g.requestDirectory()
			}
		} else {
			g.directoryPicker(c)
			if ui.Button(c, tr("添加目录")).IconOnly().Icon(addDirectoryIcon).Width(36).Tooltip(tr("添加目录")).Clicked() {
				g.directoryPickerOpen = false
				g.requestDirectory()
			}
		}
		refresh := ui.Button(c, tr("刷新")).Outline().MinWidth(48)
		if g.library != nil && g.directory != "" {
			refresh.Tooltip(tr("自动刷新：") + g.directory)
		}
		if refresh.Clicked() {
			g.refreshLocal()
		}
		ui.Row(c).Gap(2).Children(func() {
			for i, label := range []string{tr("全部"), tr("图片"), tr("视频")} {
				button := ui.Button(c, label).MinWidth(42).PadX(6)
				if i != g.filter {
					button.Ghost()
				}
				if button.Clicked() {
					g.filter = i
					g.persistPreferences()
				}
			}
		})
		button := ui.Button(c, tr("收藏"))
		if !g.localFavoritesOnly {
			button.Outline()
		}
		if button.Clicked() {
			g.localFavoritesOnly = !g.localFavoritesOnly
			g.localList.ScrollTo(0, ui.ListStart)
		}
		ui.Spacer(c).Grow(1)
		g.displayOptions(c)
	})
	if g.libraryStatus != "" {
		ui.Wrap(c, g.libraryStatus).Muted()
	}
	if g.tray != nil && g.library != nil {
		p := g.tray.schedule.preferences
		ui.Row(c).Items(ui.Center).Gap(6).Children(func() {
			g.rotationEditor.folderButton(c, g.library, p)
			if g.rotationEditor.selected != nil && !g.rotationEditor.folders {
				g.selectAllWallpapersButton(c)
			} else if ui.Button(c, tr("选择壁纸")).Outline().Clicked() {
				g.rotationEditor = newRotationEditor(g.library, p, false)
			}
			if p.Source == sourceLocal && p.Interval != "" {
				ui.Text(c, fmt.Sprintf(tr("正在轮换：%s"), rotationSummary(p))).Ellipsis().Grow(1)
			}
		})
		g.rotationEditor.view(c, g.rotateSelection)
	}
}

func (g *gallery) selectAllWallpapersButton(c ui.C) {
	selected := g.rotationEditor.selected
	hasMatches, allSelected := false, true
	for _, pic := range g.pictures {
		if g.matches(pic) {
			hasMatches = true
			if !selected[pic.path] {
				allSelected = false
				break
			}
		}
	}
	label := tr("全选")
	if hasMatches && allSelected {
		label = tr("取消全选")
	}
	if ui.Button(c.Key("select-all-wallpapers"), label).Outline().Disabled(!hasMatches).Clicked() {
		for _, pic := range g.pictures {
			if !g.matches(pic) {
				continue
			}
			if allSelected {
				delete(selected, pic.path)
			} else {
				selected[pic.path] = true
			}
		}
	}
}

func (g *gallery) displayOptions(c ui.C) {
	button := ui.Button(c, tr("显示 ▾")).Outline().Icon(layoutIcon).PadX(8).MinWidth(66)
	if button.Clicked() {
		g.displayOpen = !g.displayOpen
	}
	ui.Popover(c, button, &g.displayOpen, ui.PopoverSpec{Width: 280, Align: ui.End}, func() {
		if g.tab == 0 {
			ui.Text(c, fmt.Sprintf(tr("%d 个素材"), len(g.pictures))).Muted()
			order := tr("大小：从大到小")
			if g.ascending {
				order = tr("大小：从小到大")
			}
			if ui.Button(c, order).Ghost().FillWidth().Clicked() {
				g.ascending = !g.ascending
				g.displayOpen = false
				g.persistPreferences()
			}
		}
		g.sizeSlider(c)
	})
}

func (g *gallery) directoryPicker(c ui.C) {
	directories := g.library.Settings().Directories
	label := tr("全部目录")
	if len(directories) > 1 {
		label = fmt.Sprintf("%s (%d)", label, len(directories))
	}
	switch g.localScope {
	case "@downloads":
		label = tr("在线下载")
	case "":
	default:
		label = filepath.Base(g.localScope)
	}
	button := ui.Button(c.Key("library-scope"), label+" ▾").Outline().Width(106).Ellipsis()
	if g.localScope != "" && g.localScope != "@downloads" {
		button.Tooltip(g.localScope)
		g.folderRotationMenu(c, button, g.localScope)
	}
	if button.Clicked() {
		g.directoryPickerOpen = !g.directoryPickerOpen
	}
	ui.Popover(c, button, &g.directoryPickerOpen, ui.PopoverSpec{Width: 242, Padding: 8, Align: ui.Start}, func() {
		ui.Row(c).Gap(4).Children(func() {
			if ui.Button(c, tr("全部目录")).Ghost().Clicked() {
				g.setLocalScope("")
			}
			if ui.Button(c, tr("在线下载")).Ghost().Clicked() {
				g.setLocalScope("@downloads")
			}
		})
		if len(directories) > 0 {
			ui.Scroll(c).Height(float32(min(152, 38*len(directories)))).FillWidth().Children(func() {
				for _, entry := range directories {
					path := entry.Path
					ui.Row(c.Key(path)).Gap(4).Children(func() {
						dirButton := ui.Button(c, filepath.Base(path)).Ghost().Width(134).Ellipsis().Tooltip(path)
						g.folderRotationMenu(c, dirButton, path)
						if dirButton.Clicked() {
							g.setLocalScope(path)
						}
						if ui.Button(c, tr("移除目录")).Ghost().Clicked() {
							g.removeLocalDirectory(path)
						}
					})
				}
			})
		}
	})
}

func (g *gallery) setLocalScope(scope string) {
	g.directoryPickerOpen = false
	g.localScope = scope
	g.syncLocal()
	g.persistPreferences()
}

func (g *gallery) removeLocalDirectory(path string) {
	go func() {
		err := g.library.RemoveDirectory(path)
		g.post(func() {
			if err != nil {
				g.status = err.Error()
				return
			}
			if g.localScope == path {
				g.localScope = ""
			}
			g.syncLocal()
		})
	}()
}
