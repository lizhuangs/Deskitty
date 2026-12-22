package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func workspaceTestGallery(t *testing.T) *gallery {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	g := &gallery{cardSize: ui.SliderState{Value: 30}, previewImage: func(string) {}, previewVideo: func(string) {}}
	g.lifetime = ctx
	return g
}

func workspaceTestDriver(t *testing.T, g *gallery) *app.Driver {
	t.Helper()
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), app.Config{
		Width: 920, Height: 640, Invalidator: &g.wake,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	return driver
}

func waitWorkspace(t *testing.T, driver *app.Driver, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := driver.Pump(); err != nil {
			t.Fatal(err)
		}
		if ready() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("workspace operation did not finish")
}

func TestWorkspaceTabSwitching(t *testing.T) {
	g := workspaceTestGallery(t)
	g.feeds[1].loaded, g.feeds[2].loaded = true, true
	g.feeds[1].items = []OnlineItem{{ID: "1", Title: "dynamic sample", Type: 1}}
	g.feeds[2].items = []OnlineItem{{ID: "2", Title: "static sample", Type: 2}}
	g.pictures = []picture{{path: "local.png", name: "local sample"}}
	driver := workspaceTestDriver(t, g)
	for _, entry := range []struct {
		label string
		tab   int
	}{{"动态壁纸", 1}, {"静态壁纸", 2}, {"本地目录", 0}, {"动态壁纸", 1}} {
		clickGalleryControl(t, driver, entry.label, gfx.PointerButtonPrimary)
		if g.tab != entry.tab {
			t.Fatalf("tab = %d, want %d", g.tab, entry.tab)
		}
	}
	if len(g.pictures) != 1 || len(g.feeds[1].items) != 1 || len(g.feeds[2].items) != 1 {
		t.Fatal("switching tabs discarded loaded media")
	}
}

func TestWorkspaceLocalizedNavigation(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	for _, test := range []struct{ tag, local, static string }{
		{"zh-Hans", "本地目录", "静态壁纸"},
		{"en", "Local folders", "Static wallpapers"},
		{"zh-Hant", "本機資料夾", "靜態桌布"},
		{"ja", "ローカルフォルダー", "静止画の壁紙"},
		{"ko", "로컬 폴더", "정적 배경 화면"},
	} {
		t.Run(test.tag, func(t *testing.T) {
			setLanguage(test.tag)
			g := workspaceTestGallery(t)
			g.openSettings = func() {}
			g.feeds[2].loaded = true
			driver := workspaceTestDriver(t, g)
			// 模拟 920 宽的窗口扣除系统按钮后的标题栏。
			if err := driver.Resize(782, 640); err != nil {
				t.Fatal(err)
			}
			var local, search, settings gfx.Rect
			for _, hit := range driver.Snapshot().Hits {
				switch hit.Label {
				case test.local:
					local = hit.Bounds
				case tr("壁纸搜索"):
					search = hit.Bounds
				case tr("设置"):
					settings = hit.Bounds
				}
			}
			if local.Width == 0 || search.Width < 70 || search.Y >= windowTitlebarHeight ||
				local.X+local.Width > search.X || search.X+search.Width > settings.X || settings.X+settings.Width > 782 {
				t.Fatalf("titlebar layout: local=%v search=%v settings=%v", local, search, settings)
			}
			clickGalleryControl(t, driver, test.static, gfx.PointerButtonPrimary)
			if g.tab != 2 {
				t.Fatalf("static wallpaper tab = %d", g.tab)
			}
			clickGalleryControl(t, driver, test.local, gfx.PointerButtonPrimary)
			if g.tab != 0 {
				t.Fatalf("local folders tab = %d", g.tab)
			}
		})
	}
}

func TestOnlineDisplayOptions(t *testing.T) {
	g := workspaceTestGallery(t)
	driver := workspaceTestDriver(t, g)
	if err := driver.Resize(865, 640); err != nil {
		t.Fatal(err)
	}
	for tab, label := range []string{"动态壁纸", "静态壁纸"} {
		feed := &g.feeds[tab+1]
		feed.loaded = true
		for i, name := range []string{"发现", "热榜", "动漫插画", "治愈", "科幻未来", "美女人像", "萌宠", "趣味打工人", "风光美景", "高级设计", "游戏"} {
			id := i
			if name == "热榜" {
				id = -2
			}
			feed.discovery.categories = append(feed.discovery.categories, browseCategory{ID: id, Name: name})
		}
		clickGalleryControl(t, driver, label, gfx.PointerButtonPrimary)
		bounds := map[string]gfx.Rect{}
		for _, hit := range driver.Snapshot().Hits {
			if !hit.IsLabel {
				bounds[hit.Label] = hit.Bounds
			}
		}
		menu, last := bounds["显示 ▾"], bounds["游戏"]
		if menu.Width == 0 || last.Width == 0 || menu.X < last.X+last.Width || last.Y != bounds["发现"].Y ||
			bounds["刷新"].Width != 0 || bounds["卡片大小"].Width != 0 {
			t.Fatalf("%s toolbar layout: %v", label, bounds)
		}
		clickGalleryControl(t, driver, "显示 ▾", gfx.PointerButtonPrimary)
		clickGalleryControl(t, driver, "卡片大小", gfx.PointerButtonPrimary)
		if g.gridPrefs.Normal != 3 || g.cardSize.Value != minCardSize {
			t.Fatal("display slider did not change the card size")
		}
		clickGalleryControl(t, driver, "显示 ▾", gfx.PointerButtonPrimary)
	}
}

func TestWorkspaceOnlineContextFavorite(t *testing.T) {
	g := workspaceTestGallery(t)
	g.application, g.downloads = &app.Application{}, &DownloadManager{}
	var err error
	g.favorites, err = NewFavoritesStore(filepath.Join(t.TempDir(), "favorites.json"))
	if err != nil {
		t.Fatal(err)
	}
	g.tab, g.feeds[2].loaded = 2, true
	g.feeds[2].items = []OnlineItem{{ID: "42", Title: "favorite sample", Type: 2}}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "预览 favorite sample", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "加入收藏", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.favorites.Contains("42") && g.status != "" })
	if g.previewIntent != 0 || g.preview != nil {
		t.Fatal("context menu favorite unexpectedly requested a preview")
	}
}

func TestLocalCardFavoritePreviewAfterReload(t *testing.T) {
	g := workspaceTestGallery(t)
	dir := t.TempDir()
	file := picture{path: filepath.Join(dir, "local.png"), name: "本地壁纸"}
	writeLibraryTestPNG(t, file.path)
	g.pictures = []picture{file}
	store := filepath.Join(dir, "favorites.json")
	var err error
	g.favorites, err = NewFavoritesStore(store)
	if err != nil {
		t.Fatal(err)
	}
	var previewed string
	g.previewImage = func(path string) { previewed = path }
	driver := workspaceTestDriver(t, g)
	menu := func() { clickGalleryControl(t, driver, "预览 本地壁纸", gfx.PointerButtonSecondary) }
	menu()
	clickedPreview := false
	for _, hit := range driver.Snapshot().Hits {
		if hit.Role == gfx.RoleMenuItem && hit.Label == "下载" {
			t.Fatal("download action shown for a local file")
		}
		if hit.Role == gfx.RoleMenuItem && hit.Label == "预览" && !hit.IsLabel {
			b := hit.Bounds
			if err := driver.ClickButton(b.X+b.Width/2, b.Y+b.Height/2, gfx.PointerButtonPrimary); err != nil {
				t.Fatal(err)
			}
			clickedPreview = true
		}
	}
	if !clickedPreview || previewed != file.path {
		t.Fatalf("previewed %q", previewed)
	}
	menu()
	clickGalleryControl(t, driver, "加入收藏", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.status != "" && g.favorites.Contains(localFavoriteItem(file).ID) })
	g.favorites, err = NewFavoritesStore(store)
	if err != nil {
		t.Fatal(err)
	}
	clickGalleryControl(t, driver, "收藏", gfx.PointerButtonPrimary)
	if !g.localFavoritesOnly || !g.matches(file) || g.matches(picture{path: "other.png"}) {
		t.Fatal("local favorites filter lost the saved selection")
	}
	clickGalleryControl(t, driver, "静态壁纸", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "收藏", gfx.PointerButtonPrimary)
	menu()
	clickGalleryControl(t, driver, "取消收藏", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return len(g.favorites.List(2)) == 0 })
}

func TestWorkspaceCoverText(t *testing.T) {
	cover := workspaceDownloadPNG(t, 60)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/cover":
			_, _ = w.Write(cover)
		case r.Method == http.MethodHead && r.URL.Path == "/4k":
			w.Header().Set("Content-Length", "2137763")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "local.png")
	writeLibraryTestPNG(t, path)
	g := workspaceTestGallery(t)
	g.pictures = []picture{{path: path, name: "local sample"}}
	g.feeds[1].loaded = true
	g.feeds[1].items = []OnlineItem{{
		ID: "1", Title: "online sample", Type: 1, Width: 3840, Height: 2160,
		CoverURL: server.URL + "/cover", Resolutions: map[string]string{"url_4k": server.URL + "/4k"},
	}}
	g.downloads = NewDownloadManager(NewOnlineClient(), t.TempDir(), t.TempDir())
	g.startThumbnails()
	driver := workspaceTestDriver(t, g)
	hasText := func(want string) bool {
		for _, text := range driver.Snapshot().Texts {
			if strings.Contains(text.Value, want) {
				return true
			}
		}
		return false
	}
	waitWorkspace(t, driver, func() bool { return g.thumbnails[path].Pix != nil })
	if hasText("4×4") || !hasText("local sample") {
		t.Fatalf("unexpected local cover text: %v", driver.Snapshot().Texts)
	}
	clickGalleryControl(t, driver, "动态壁纸", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.thumbnails["online:1"].Pix != nil })
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if hasText("3840×2160") || hasText(" MB") || !hasText("online sample") {
		t.Fatalf("unexpected online cover text: %v", driver.Snapshot().Texts)
	}
}

func TestWorkspaceOnlinePaging(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/4665" {
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{}})
			return
		}
		var body struct {
			Cursor string `json:"cursor"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		request := requests.Add(1)
		page := OnlinePage{}
		start, end := 1, 41
		if body.Cursor == "page-two" {
			start, end = 41, 44
		} else {
			page.NextCursor, page.HasMore = "page-two", true
		}
		if request > 2 {
			start, end = 0, 0
			page.NextCursor, page.HasMore = "", false
		}
		for id := start; id < end; id++ {
			page.Items = append(page.Items, OnlineItem{ID: fmt.Sprint(id), Title: fmt.Sprintf("sample %d", id)})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": page})
	}))
	t.Cleanup(server.Close)
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "静态壁纸", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.feeds[2].loaded && !g.feeds[2].loading })
	if len(g.feeds[2].items) != 40 {
		t.Fatalf("first page has %d items", len(g.feeds[2].items))
	}
	g.feeds[2].lists[0].ScrollToEnd()
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	waitWorkspace(t, driver, func() bool {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		return len(g.feeds[2].items) == 43 && !g.feeds[2].loading
	})
	if requests.Load() < 2 {
		t.Fatalf("paging state: hasMore=%v requests=%d", g.feeds[2].hasMore, requests.Load())
	}
}

func TestWorkspaceLocalDeleteConfirmation(t *testing.T) {
	g := workspaceTestGallery(t)
	path := filepath.Join(t.TempDir(), "delete sample.png")
	if err := os.WriteFile(path, []byte("temporary sample"), 0600); err != nil {
		t.Fatal(err)
	}
	g.pictures = []picture{{path: path, name: "delete sample.png"}}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "预览 delete sample.png", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "删除…", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "取消", gfx.PointerButtonPrimary)
	if _, err := os.Stat(path); err != nil || len(g.pictures) != 1 || g.deleteOpen {
		t.Fatalf("cancel changed local file: %v", err)
	}
	clickGalleryControl(t, driver, "预览 delete sample.png", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "删除…", gfx.PointerButtonPrimary)
	// 直接展示永久删除确认，避免测试触碰真实系统回收站。
	g.permanentDelete = true
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	clickGalleryControl(t, driver, "永久删除", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return !g.deleting && len(g.pictures) == 0 })
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("confirmed file still exists: %v", err)
	}
}

func TestWorkspaceLocalToolbarKeepsDirectoryActionsInPopover(t *testing.T) {
	g := workspaceTestGallery(t)
	library, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	g.library = library
	directory := t.TempDir()
	if err := library.SelectDirectory(directory); err != nil {
		t.Fatal(err)
	}
	g.syncLocal()
	driver, err := app.NewDriver(ui.Configure(ui.NewPage(ui.PageConfig{View: g.page}), app.Config{
		Width: 460, Height: 420, Invalidator: &g.wake,
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	for _, width := range []int{920, 460} {
		if err := driver.Resize(width, 420); err != nil {
			t.Fatal(err)
		}
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		toolbar := map[string]bool{"全部目录 ▾": true, "添加目录": true, "刷新": true, "全部": true, "图片": true, "视频": true, "显示 ▾": true}
		var top float32
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == "移除目录" || hit.Label == "卡片大小" {
				t.Fatalf("secondary control visible in toolbar: %s", hit.Label)
			}
			if toolbar[hit.Label] && !hit.IsLabel && !hit.Backdrop {
				if top == 0 {
					top = hit.Bounds.Y
				}
				if hit.Bounds.Y != top || hit.Bounds.X+hit.Bounds.Width > float32(width) {
					t.Fatalf("toolbar control outside its row: %s %+v", hit.Label, hit.Bounds)
				}
				if hit.Label == "全部目录 ▾" && hit.Bounds.Width > 110 {
					t.Fatalf("directory picker stretched to %.0f px", hit.Bounds.Width)
				}
				delete(toolbar, hit.Label)
			}
		}
		if len(toolbar) != 0 {
			t.Fatalf("missing toolbar controls: %v", toolbar)
		}
		snapshot := driver.Snapshot()
		for i, text := range snapshot.Texts {
			switch text.Value {
			case "全部", "图片", "视频", "刷新", "显示 ▾":
				if text.HasClip && snapshot.TextWidths[i] > text.ClipOf.Width {
					t.Fatalf("toolbar label %q needs %.1f px, only %.1f px are available", text.Value, snapshot.TextWidths[i], text.ClipOf.Width)
				}
			}
		}
	}
	if err := driver.QueueOpenDirectory("", app.ErrCanceled); err != nil {
		t.Fatal(err)
	}
	clickGalleryControl(t, driver, "添加目录", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool {
		_, opened := driver.LastOpenDirectoryRequest()
		return opened
	})
	clickGalleryControl(t, driver, "全部目录 ▾", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "在线下载", gfx.PointerButtonPrimary)
	if g.localScope != "@downloads" {
		t.Fatal("directory popover did not change the library scope")
	}
	clickGalleryControl(t, driver, "在线下载 ▾", gfx.PointerButtonPrimary)
	clickGalleryControl(t, driver, "移除目录", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return g.directory == "" && len(library.Settings().Directories) == 0 })
	if _, err := os.Stat(directory); err != nil {
		t.Fatalf("removing the library directory touched the filesystem: %v", err)
	}
}

func TestWorkspaceVirtualGridPaintsVisibleCards(t *testing.T) {
	g := workspaceTestGallery(t)
	const total = 10000
	painted := 0
	last := -1
	page := ui.NewPage(ui.PageConfig{View: func(c ui.C) {
		painted = 0
		ui.Column(c).Fill().Children(func() {
			g.grid(c, &g.localList, total, func(c ui.C, index int, width float32) {
				painted++
				last = max(last, index)
				ui.Column(c.KeyInt(index)).Width(width).Height(120).Children(func() {
					ui.Text(c, fmt.Sprintf("card %d", index))
				})
			})
		})
	}})
	driver, err := app.NewDriver(ui.Configure(page, app.Config{Width: 920, Height: 640}), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if painted <= 0 || painted > 100 {
		t.Fatalf("painted %d cards from %d entries", painted, total)
	}
	g.localList.ScrollToEnd()
	for range 3 {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
	}
	if painted <= 0 || painted > 100 || last != total-1 {
		t.Fatalf("end paint: cards=%d last=%d", painted, last)
	}
}

func TestWorkspaceKeepsIndependentScrollPositions(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab = 1
	g.feeds[1].loaded, g.feeds[2].loaded = true, true
	g.favorites = &FavoritesStore{records: make(map[string]FavoriteRecord)}
	for i := range 250 {
		item := OnlineItem{ID: fmt.Sprint(i + 1), Title: fmt.Sprintf("dynamic %d", i), Type: 1}
		g.feeds[1].items = append(g.feeds[1].items, item)
		g.favorites.records[item.ID] = FavoriteRecord{Item: item, AddedAt: time.Unix(int64(i), 0)}
		g.feeds[2].items = append(g.feeds[2].items, OnlineItem{ID: fmt.Sprint(i + 501), Title: fmt.Sprintf("static %d", i), Type: 2})
	}
	driver := workspaceTestDriver(t, g)
	paint := func() {
		t.Helper()
		for range 2 {
			if err := driver.Paint(); err != nil {
				t.Fatal(err)
			}
		}
	}
	g.feeds[1].lists[0].ScrollTo(20, ui.ListStart)
	paint()
	recommendFirst, _ := g.feeds[1].lists[0].Visible()
	if recommendFirst <= 0 {
		t.Fatal("recommendation did not scroll")
	}
	clickGalleryControl(t, driver, "静态壁纸", gfx.PointerButtonPrimary)
	paint()
	if first, _ := g.feeds[2].lists[0].Visible(); first != 0 {
		t.Fatalf("new static tab inherited row %d", first)
	}
	clickGalleryControl(t, driver, "动态壁纸", gfx.PointerButtonPrimary)
	paint()
	if first, _ := g.feeds[1].lists[0].Visible(); first != recommendFirst {
		t.Fatalf("recommendation returned to row %d, want %d", first, recommendFirst)
	}
	clickGalleryControl(t, driver, "收藏", gfx.PointerButtonPrimary)
	paint()
	if first, _ := g.feeds[1].lists[1].Visible(); first != 0 {
		t.Fatalf("new favorites view inherited row %d", first)
	}
	g.feeds[1].lists[1].ScrollTo(35, ui.ListStart)
	paint()
	favoriteFirst, _ := g.feeds[1].lists[1].Visible()
	clickGalleryControl(t, driver, "推荐", gfx.PointerButtonPrimary)
	paint()
	if first, _ := g.feeds[1].lists[0].Visible(); first != recommendFirst {
		t.Fatalf("recommendation inherited favorites row %d", first)
	}
	clickGalleryControl(t, driver, "收藏", gfx.PointerButtonPrimary)
	paint()
	if first, _ := g.feeds[1].lists[1].Visible(); first != favoriteFirst || first <= 0 {
		t.Fatalf("favorites returned to row %d, want %d", first, favoriteFirst)
	}
}
func TestPlayingWallpaperHidesStopButton(t *testing.T) {
	g := workspaceTestGallery(t)
	g.tab = 1
	g.feeds[1].loaded = true
	g.dynamic = &desktopVideo{}
	driver := workspaceTestDriver(t, g)
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "停止动态壁纸" {
			t.Fatal("unexpected stop button during playback")
		}
	}
}
