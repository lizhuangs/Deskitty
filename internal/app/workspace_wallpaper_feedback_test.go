package app

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
)

func TestWallpaperCardTracksTransferAndPlatformResult(t *testing.T) {
	data := workspaceDownloadPNG(t, 120)
	finishMedia := make(chan struct{})
	var release sync.Once
	unblock := func() { release.Do(func() { close(finishMedia) }) }
	var mediaHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/4668" {
			fmt.Fprintf(w, `{"code":0,"data":{"detail":{"cos_url":"http://%s/image"}}}`, r.Host)
			return
		}
		mediaHits.Add(1)
		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		n := len(data) / 2
		_, _ = w.Write(data[:n])
		w.(http.Flusher).Flush()
		select {
		case <-finishMedia:
		case <-r.Context().Done():
			return
		}
		_, _ = w.Write(data[n:])
	}))
	defer func() { unblock(); server.Close() }()
	g := workspaceTestGallery(t)
	g.tab = 2
	item := OnlineItem{ID: "103", Type: 2, Title: "海岸"}
	g.feeds[2].loaded = true
	g.feeds[2].items = []OnlineItem{item}
	client := &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	g.downloads = NewDownloadManager(client, t.TempDir(), t.TempDir())
	results := make(chan error, 2)
	g.apply = func(string) error { return <-results }
	driver := workspaceTestDriver(t, g)
	hasText := func(want string) bool {
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		for _, label := range driver.Snapshot().Texts {
			if strings.Contains(label.Value, want) {
				return true
			}
		}
		return false
	}
	g.startOnlineDownload(item, false)
	waitWorkspace(t, driver, func() bool { return hasText("%") })
	progress := func(label string) gfx.Hit {
		for _, hit := range driver.Snapshot().Hits {
			if hit.Role == gfx.RoleProgressBar && hit.Label == label {
				return hit
			}
		}
		t.Fatalf("progress bar %q missing", label)
		return gfx.Hit{}
	}
	if bar := progress("壁纸下载进度"); !bar.Range.Set || bar.Range.Now < 48 || bar.Range.Now > 50.1 {
		t.Fatalf("unexpected transfer range: %+v", bar.Range)
	}
	g.startOnlineDownload(item, true)
	g.startOnlineDownload(item, true)
	if g.intent != 1 || !g.wallpaperBusy(item.ID) {
		t.Fatal("duplicate apply or lost existing transfer")
	}
	unblock()
	waitWorkspace(t, driver, func() bool { return g.applying && hasText("正在应用") })
	if bar := progress("壁纸处理进度"); bar.Range.Set {
		t.Fatal("application reported an invented percentage")
	}
	if hasText("应用成功") {
		t.Fatal("success before platform confirmation")
	}
	results <- errors.New("test rejection")
	waitWorkspace(t, driver, func() bool { return !g.applying && hasText("设置失败") })
	if !strings.Contains(g.status, "test rejection") || g.active != "" {
		t.Fatal("missing platform error")
	}
	g.startOnlineDownload(item, true)
	waitWorkspace(t, driver, func() bool { return g.applying && hasText("正在应用") })
	results <- nil
	waitWorkspace(t, driver, func() bool { return g.active != "" && hasText("应用成功") })
	if hasText("已设置壁纸") || hasText("已加载 ") || hasText("加载更多") {
		t.Fatal("unexpected persistent feed status or paging button")
	}
	if mediaHits.Load() != 1 || g.wallpaperBusy(item.ID) {
		t.Fatal("cached retry issued another transfer or remained busy")
	}
	state := g.downloadsState[item.ID]
	until := time.Until(state.hideAfter)
	if until <= 0 || until > 3*time.Second {
		t.Fatalf("unexpected success notice lifetime %v", until)
	}
	state.hideAfter = time.Now().Add(-time.Second)
	g.downloadsState[item.ID] = state
	if hasText("应用成功") {
		t.Fatal("expired success notice still covers card")
	}
}

func TestLocalWallpaperFeedbackKeepsLatestQueuedRequest(t *testing.T) {
	g := workspaceTestGallery(t)
	g.pictures = []picture{{path: "a.png", name: "A"}, {path: "b.png", name: "B"}, {path: "c.png", name: "C"}}
	started := make(chan string, 3)
	results := make(chan error, 3)
	g.apply = func(path string) error { started <- path; return <-results }
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "预览 A", gfx.PointerButtonSecondary)
	clickGalleryControl(t, driver, "设为静态壁纸", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return len(started) == 1 })
	g.startLocalWallpaper("b.png", false)
	g.startLocalWallpaper("c.png", false)
	if g.wallpaperState("b.png").message != "设置已取消" || g.wallpaperState("c.png").message != "等待应用…" {
		t.Fatal("queued intent statuses did not follow latest selection")
	}
	displaced := g.downloadsState["b.png"]
	if displaced.busy || !displaced.hideAfter.After(time.Now()) || time.Until(displaced.hideAfter) > 3*time.Second {
		t.Fatalf("displaced request did not finish with a temporary notice: %+v", displaced)
	}
	results <- nil
	waitWorkspace(t, driver, func() bool { return len(started) == 2 })
	if a, c := <-started, <-started; a != "a.png" || c != "c.png" {
		t.Fatalf("applied %q then %q", a, c)
	}
	results <- nil
	waitWorkspace(t, driver, func() bool { return !g.applying && g.active == "c.png" })
	if g.wallpaperState("a.png").message != "设置已取消" || g.wallpaperState("c.png").message != "应用成功" {
		t.Fatal("wrong card received the platform confirmation")
	}
}
