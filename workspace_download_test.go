package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func workspaceDownloadPNG(t *testing.T, shade uint8) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 3, 3))
	im.Set(0, 0, color.RGBA{R: shade, A: 255})
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestWorkspaceDownloadApplies4KAndRegistersLocal(t *testing.T) {
	highResolution, preview := workspaceDownloadPNG(t, 200), workspaceDownloadPNG(t, 10)
	var previewHits atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/4668":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"detail": map[string]any{
				"cos_url": server.URL + "/original", "preview_url": server.URL + "/preview",
				"resolutions": map[string]string{"url_4k": server.URL + "/4k?token=keep"},
			}}})
		case "/4k":
			if r.URL.RawQuery != "token=keep" {
				t.Error("query was lost")
			}
			_, _ = w.Write(highResolution)
		case "/original", "/preview":
			previewHits.Add(1)
			_, _ = w.Write(preview)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	var err error
	g.library, err = openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	latest := t.TempDir()
	if err = g.library.SelectDirectory(latest); err != nil {
		t.Fatal(err)
	}
	client := NewOnlineClient()
	client.BaseURL = server.URL + "/"
	g.downloads = NewDownloadManager(client, t.TempDir(), t.TempDir())
	applied := make(chan string, 1)
	g.apply = func(path string) error { applied <- path; return nil }
	driver := workspaceTestDriver(t, g)
	g.startOnlineDownload(OnlineItem{ID: "51", Title: "original", Type: 2}, true)
	waitWorkspace(t, driver, func() bool { return g.active != "" && !g.applying })
	path := <-applied
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(contents, highResolution) || previewHits.Load() != 0 {
		t.Fatal("wallpaper did not use 4K content")
	}
	if filepath.Ext(path) != ".png" {
		t.Fatal("original format not retained")
	}
	registered := g.library.Snapshot("@downloads")
	canonicalPath, err := canonicalLibraryPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(registered) != 1 || registered[0].path != canonicalPath || len(g.pictures) != 1 {
		t.Fatal("download not registered in local gallery")
	}
	canonicalLatest, err := canonicalLibraryPath(latest)
	if err != nil {
		t.Fatal(err)
	}
	if g.library.Settings().LatestDirectory != canonicalLatest {
		t.Fatal("download changed latest watched directory")
	}
}

func TestWorkspaceDownloadAppliesOnlyLatestIntent(t *testing.T) {
	original := workspaceDownloadPNG(t, 190)
	started, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/4668" {
			var body struct {
				ID string `json:"content_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"detail": map[string]string{"cos_url": server.URL + "/" + body.ID}}})
			return
		}
		if r.URL.Path == "/61" {
			close(started)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		_, _ = w.Write(original)
	}))
	defer func() { releaseOnce.Do(func() { close(release) }); server.Close() }()
	g := workspaceTestGallery(t)
	var err error
	g.library, err = openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	client := NewOnlineClient()
	client.BaseURL = server.URL + "/"
	g.downloads = NewDownloadManager(client, t.TempDir(), t.TempDir())
	var mu sync.Mutex
	var applied []string
	g.apply = func(path string) error { mu.Lock(); defer mu.Unlock(); applied = append(applied, path); return nil }
	driver := workspaceTestDriver(t, g)
	g.startOnlineDownload(OnlineItem{ID: "61", Title: "slow A", Type: 2}, true)
	waitWorkspace(t, driver, func() bool {
		select {
		case <-started:
			return true
		default:
			return false
		}
	})
	g.startOnlineDownload(OnlineItem{ID: "62", Title: "fast B", Type: 2}, true)
	waitWorkspace(t, driver, func() bool { return g.active != "" && !g.applying })
	releaseOnce.Do(func() { close(release) })
	waitWorkspace(t, driver, func() bool { return !g.downloadsState["61"].busy && len(g.pictures) == 2 })
	mu.Lock()
	defer mu.Unlock()
	if len(applied) != 1 || filepath.Base(applied[0]) != "wallpaper_62.png" || g.active != applied[0] {
		t.Fatalf("stale intent applied: %v active=%s", applied, g.active)
	}
	if len(g.library.Snapshot("@downloads")) != 2 {
		t.Fatal("both completed downloads should be registered")
	}
}
