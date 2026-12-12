package app

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type onlineFeed struct {
	dislikesPending                         map[string]bool
	discovery                               discoveryHome
	category                                int
	viewed, reported                        map[string]bool
	retryRefresh                            bool
	items                                   []OnlineItem
	cursor                                  string
	hasMore, loading, loaded, favoritesOnly bool
	err                                     string
	generation                              uint64
	cancel                                  context.CancelFunc
	lists                                   [2]ui.ListState
	emptyPages                              int
}

type thumbnailJob struct {
	key, path string
	limit     int
	item      *OnlineItem
	video     bool
	manager   *DownloadManager
}
type downloadStatus struct {
	path        string
	message     string
	busy        bool
	fetching    bool
	token       uint64
	done, total int64
	hideAfter   time.Time
}

type workspaceState struct {
	gridPositions                         map[*ui.ListState]gridPosition
	lastGrid                              *ui.ListState
	previewPath                           string
	deletionTarget                        picture
	deletionPermanent                     bool
	libraryStatus                         string
	prefsGeneration                       atomic.Uint64
	deletingWindow                        *app.Window
	thumbFailed                           map[string]bool
	library                               *localLibrary
	client                                *OnlineClient
	downloads                             *DownloadManager
	favorites                             *FavoritesStore
	lifetime                              context.Context
	shutdown                              context.CancelFunc
	tab                                   int
	cardIDs                               map[string]int
	localScope                            string
	localFavoritesOnly                    bool
	localList                             ui.ListState
	feeds                                 [3]onlineFeed
	directoryPickerOpen, displayOpen      bool
	gridSlider                            ui.SliderState
	gridPrefs                             gridPreferences
	maximized, fullscreen                 bool
	deleteOpen, permanentDelete, deleting bool
	deleteTarget                          picture
	deleteError                           string
	thumbJobs                             []thumbnailJob
	thumbRequests                         map[string]int
	thumbPending                          map[string]thumbnailTask
	thumbContext                          context.Context
	thumbKeys                             map[string]string
	thumbLimits                           map[string]int
	thumbBytes                            int64
	thumbOrder                            []string
	thumbVisible                          map[string]bool
	thumbCancel                           context.CancelFunc
	downloadsState                        map[string]downloadStatus
	intent                                uint64
	previewIntent                         uint64
	previewCancel                         context.CancelFunc
}

func (g *gallery) post(fn func()) {
	update := func() {
		if !g.stopped {
			fn()
		}
	}
	if !g.wake.Post(update) && g.application != nil {
		g.application.Post(func() {
			update()
			g.wake.Invalidate()
		})
	}
}

func (g *gallery) switchTab(tab int) {
	if g.searchPage != nil {
		g.leaveDiscoveryDetails()
		g.closeSearch()
	}
	g.clearSearchInput()
	if g.tab == tab {
		return
	}
	old := &g.feeds[g.tab]
	if old.cancel != nil {
		old.cancel()
		old.generation++
		old.loading = false
	}
	g.leaveDiscoveryDetails()
	g.lastGrid = nil
	g.directoryPickerOpen, g.displayOpen = false, false
	g.tab = tab
	g.persistPreferences()
	if tab != 0 && !g.feeds[tab].loaded {
		g.loadOnline(tab, false)
	}
}

func (g *gallery) bitmap(key string) gfx.Bitmap { return g.thumbnails[key] }
