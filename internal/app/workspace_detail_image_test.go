package app

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestDetailImageUsesHighResolutionAndDedicatedCache(t *testing.T) {
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, image.NewRGBA(image.Rect(0, 0, 1920, 1080))); err != nil {
		t.Fatal(err)
	}
	var gets atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/4k":
			gets.Add(1)
			_, _ = w.Write(pngData.Bytes())
		default:
			t.Errorf("unexpected request to %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := NewDownloadManager(&OnlineClient{HTTP: server.Client()}, t.TempDir(), t.TempDir())
	card := OnlineItem{ID: "42", Type: 2, CoverURL: server.URL + "/cover"}
	detail := OnlineItem{Resolutions: map[string]string{"url_4k": server.URL + "/4k"}, CosURL: server.URL + "/cos"}
	for range 2 {
		img, err := m.detailBitmap(context.Background(), detail, card)
		if err != nil || img.Width != 1920 || img.Height != 1080 {
			t.Fatalf("high resolution bitmap = %dx%d, err=%v", img.Width, img.Height, err)
		}
	}
	if gets.Load() != 1 {
		t.Fatalf("fetched image %d times", gets.Load())
	}
	if m.FullPath(card) != "" || m.existing(card, "cover") != "" || m.existing(card, filepath.Join("preview", "detail")) == "" {
		t.Fatal("detail image stored in incorrect directory")
	}
	dir := m.folder(card, "full")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "old_name_42.png"), workspaceDownloadPNG(t, 90), 0600); err != nil {
		t.Fatal(err)
	}
	img, err := m.detailBitmap(context.Background(), detail, card)
	if err != nil || img.Width != 3 || gets.Load() != 1 {
		t.Fatalf("saved original not reused: width=%d err=%v", img.Width, err)
	}
}

func TestDetailImageFallbackAndPageCancellation(t *testing.T) {
	oldStarted, oldCancelled := make(chan struct{}), make(chan struct{})
	var primary, fallback atomic.Int32
	data := workspaceDownloadPNG(t, 222)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/4668":
			var b struct {
				ID string `json:"content_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			url := "http://" + r.Host
			detail := OnlineItem{ID: b.ID, Type: 2, Resolutions: map[string]string{"url_4k": url + "/" + b.ID, "url_2k": url + "/2k"}, CosURL: url + "/" + b.ID}
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"detail": detail}})
		case "/4669":
			_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
		case "/old":
			close(oldStarted)
			<-r.Context().Done()
			close(oldCancelled)
		case "/new":
			primary.Add(1)
			http.NotFound(w, r)
		case "/2k":
			fallback.Add(1)
			_, _ = w.Write(data)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	g.downloads = NewDownloadManager(g.client, t.TempDir(), t.TempDir())
	g.tab = 2
	g.openDiscoveryDetail(OnlineItem{ID: "old", Type: 2})
	defer g.leaveDiscoveryDetails()
	driver := workspaceTestDriver(t, g)
	waitWorkspace(t, driver, func() bool {
		select {
		case <-oldStarted:
			return true
		default:
			return false
		}
	})
	old := g.detailPage
	g.openDiscoveryDetail(OnlineItem{ID: "new", Type: 2})
	waitWorkspace(t, driver, func() bool { return g.detailPage.image.Pix != nil })
	waitWorkspace(t, driver, func() bool {
		select {
		case <-oldCancelled:
			return true
		default:
			return false
		}
	})
	if primary.Load() != 1 || fallback.Load() != 1 || old.image.Pix != nil || g.detailPage.imageError {
		t.Fatalf("primary=%d fallback=%d old bitmap=%v active error=%v", primary.Load(), fallback.Load(), old.image.Pix != nil, g.detailPage.imageError)
	}
}
