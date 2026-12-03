package main

import (
	"github.com/vivaui/viva/ui"
)

func (g *gallery) syncLocal() {
	if g.library == nil {
		return
	}
	settings := g.library.Settings()
	g.directory = settings.LatestDirectory
	g.pictures = g.library.Snapshot(g.localScope)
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
				g.status = "目录读取失败：" + err.Error()
				return
			}
			g.status = ""
			g.syncLocal()
			g.persistPreferences()
		})
	}()
}

func (g *gallery) refreshLocal() {
	if g.library != nil {
		g.thumbFailed = make(map[string]bool)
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
	tab, filter, size, ascending, scope := g.tab, g.filter, g.cardSize.Value, g.ascending, g.localScope
	go func() {
		err := g.library.UpdatePreferences(func(s *appSettings) {
			if generation != g.prefsGeneration.Load() {
				return
			}
			s.LastTab = tab
			s.Filter = filter
			s.CardSize = size
			s.Ascending = ascending
			s.LocalScope = scope
		})
		if err != nil {
			g.post(func() { g.status = "保存偏好失败：" + err.Error() })
		}
	}()
}

func (g *gallery) directoryControls(c ui.C) {
	if g.library == nil {
		return
	}
	ui.Row(c).Gap(8).Children(func() {
		if ui.Button(c, "全部目录").Clicked() {
			g.localScope = ""
			g.syncLocal()
			g.persistPreferences()
		}
		if ui.Button(c, "在线下载").Clicked() {
			g.localScope = "@downloads"
			g.syncLocal()
			g.persistPreferences()
		}
	})
	ui.Scroll(c).Height(110).FillWidth().Children(func() {
		for _, entry := range g.library.Settings().Directories {
			path := entry.Path
			ui.Row(c.Key(path)).Gap(8).Children(func() {
				if ui.Button(c, path).Ghost().Clicked() {
					g.localScope = path
					g.syncLocal()
					g.persistPreferences()
				}
				if ui.Button(c, "移除目录").Clicked() {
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
			})
		}
	})
}
