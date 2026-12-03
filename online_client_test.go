package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestOnlinePagesAndFavorites(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.Header.Get("X-Guid") == "" {
			t.Error("missing session GUID")
		}
		if body["cursor"] == "next" {
			_, _ = w.Write([]byte(`{"code":0,"data":{"items":[{"id":"2","title":"second"},{"id":"3","title":"third"}],"has_more":false}}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"data":{"items":[{"id":1,"title":"first","cover_url":"cover"},{"id":2,"title":"second"}],"next_cursor":"next","has_more":true}}`))
	}))
	defer server.Close()
	client := NewOnlineClient()
	client.BaseURL = server.URL + "/"
	first, err := client.List(context.Background(), 2, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := client.List(context.Background(), 2, first.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	items := AppendOnlineItems(first.Items, second.Items)
	if len(items) != 3 || items[0].ID != "1" || !first.HasMore || second.HasMore {
		t.Fatalf("unexpected pages: %+v", items)
	}
	path := filepath.Join(t.TempDir(), "favorites.json")
	store, err := NewFavoritesStore(path)
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 2; n++ {
		if err = store.Set(items[0], true); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := NewFavoritesStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if !restored.Contains("1") || len(restored.List(2)) != 1 {
		t.Fatal("favorite not restored uniquely")
	}
	if err = restored.Set(items[0], false); err != nil {
		t.Fatal(err)
	}
	if restored.Contains("1") {
		t.Fatal("favorite not removed")
	}
}

func TestOnlineDownloadSeparatesCacheAndFull(t *testing.T) {
	var payload bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, 2, 2))
	im.Set(0, 0, color.White)
	if err := png.Encode(&payload, im); err != nil {
		t.Fatal(err)
	}
	var downloads atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/4668" {
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"detail": map[string]string{"cos_url": server.URL + "/original?token=keep"}}})
			return
		}
		if r.URL.RawQuery != "token=keep" {
			t.Error("query was lost")
		}
		downloads.Add(1)
		_, _ = w.Write(payload.Bytes())
	}))
	defer server.Close()
	c := NewOnlineClient()
	c.BaseURL = server.URL + "/"
	m := NewDownloadManager(c, filepath.Join(t.TempDir(), "cache"), filepath.Join(t.TempDir(), "download"))
	item := OnlineItem{ID: "42", Title: "wallpaper", Type: 2}
	preview, err := m.Fetch(context.Background(), item, "preview", nil)
	if err != nil {
		t.Fatal(err)
	}
	full, err := m.Fetch(context.Background(), item, "full", nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := m.Fetch(context.Background(), item, "full", nil)
	if err != nil {
		t.Fatal(err)
	}
	if full == preview || full != again || downloads.Load() != 2 || m.FullPath(item) != full {
		t.Fatal("cache/full reuse mismatch")
	}
	if filepath.Ext(full) != ".png" {
		t.Fatal("original extension was not retained")
	}
	if b, err := os.ReadFile(full); err != nil || !bytes.Equal(b, payload.Bytes()) {
		t.Fatal("original file mismatch")
	}
}

func TestOnlineVideoUsesPreviewAndFullResolution(t *testing.T) {
	// 三个完整顶层 box 用于验证下载器的 MP4 容器完整性检查。
	media := []byte{0, 0, 0, 16, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm', 0, 0, 0, 0, 0, 0, 0, 9, 'm', 'o', 'o', 'v', 0, 0, 0, 0, 9, 'm', 'd', 'a', 't', 1}
	var previewHits, fullHits atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/4668":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"detail": map[string]any{"cos_url": server.URL + "/original", "preview_url": server.URL + "/preview", "resolutions": map[string]string{"url_1080p": server.URL + "/full"}}}})
		case "/preview":
			previewHits.Add(1)
			_, _ = w.Write(media)
		case "/full":
			fullHits.Add(1)
			_, _ = w.Write(media)
		default:
			t.Errorf("unexpected URL: %s", r.URL.Path)
		}
	}))
	defer server.Close()
	c := NewOnlineClient()
	c.BaseURL = server.URL + "/"
	m := NewDownloadManager(c, filepath.Join(t.TempDir(), "cache"), filepath.Join(t.TempDir(), "download"))
	item := OnlineItem{ID: "99", Type: 1}
	for _, purpose := range []string{"preview", "full", "full"} {
		if _, err := m.Fetch(context.Background(), item, purpose, nil); err != nil {
			t.Fatal(err)
		}
	}
	if previewHits.Load() != 1 || fullHits.Load() != 1 {
		t.Fatal("incorrect video variants")
	}
}
