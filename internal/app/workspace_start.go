package app

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

func (g *gallery) initializeWorkspace() {
	g.lifetime, g.shutdown = context.WithCancel(context.Background())
	library, err := openLocalLibrary("", func() { g.post(g.syncLocal) })
	var settings appSettings
	if library != nil {
		settings = library.Settings()
	}
	setLanguage(settings.Language)
	if err != nil {
		g.status = tr("读取素材库失败：") + err.Error()
	} else {
		g.library = library
	}
	if library != nil {
		g.tab = max(0, min(2, settings.LastTab))
		g.filter = max(0, min(2, settings.Filter))
		g.cardSize.Value = max(minCardSize, min(maxCardSize, settings.CardSize))
		g.gridPrefs = settings.GridColumns
		g.ascending = settings.Ascending
		g.localScope = settings.LocalScope
		g.syncLocal()
	}
	config, _ := os.UserConfigDir()
	g.favorites, err = NewFavoritesStore(filepath.Join(config, "Deskitty", "favorites.json"))
	if err != nil {
		g.status = tr("读取收藏失败：") + err.Error()
	}
	g.client = NewOnlineClient()
	g.downloads = NewDownloadManager(g.client, "", settings.DownloadDirectory)
	go g.downloads.trimMediaCache()
	g.downloadsState = make(map[string]downloadStatus)
	g.startThumbnails()
	if library != nil {
		library.Start(g.lifetime)
	}
	if g.tab != 0 {
		g.loadOnline(g.tab, false)
	}
	g.watchPreferences()
}

func (g *gallery) watchPreferences() {
	previous, columns := g.cardSize.Value, g.gridPrefs
	g.application.PostAfter(time.Second, func() {
		if g.stopped {
			return
		}
		if previous != g.cardSize.Value || columns != g.gridPrefs {
			g.persistPreferences()
		}
		g.watchPreferences()
	})
}

func (g *gallery) closeWorkspace() {
	g.closeWallpaperInfo()
	g.clearSearchInput()
	g.closeSearch()
	g.leaveDiscoveryDetails()
	if g.shutdown != nil {
		g.shutdown()
	}
	if g.previewCancel != nil {
		g.previewCancel()
	}
	if g.library != nil {
		g.prefsGeneration.Add(1)
		_ = g.library.UpdatePreferences(func(s *appSettings) {
			s.LastTab = g.tab
			s.Filter = g.filter
			s.CardSize = g.cardSize.Value
			s.GridColumns = g.gridPrefs
			s.Ascending = g.ascending
			s.LocalScope = g.localScope
		})
		g.library.Close()
	}
}
