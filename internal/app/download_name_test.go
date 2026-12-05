package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFullWallpaperFileNames(t *testing.T) {
	for title, want := range map[string]string{
		" 吉卜力乡间小楼 ": "吉卜力乡间小楼_17", "a:/b?": "a__b__17", "... ": "wallpaper_17",
		"NUL.春天": "_NUL.春天_17", "LPT².": "_LPT²_17",
	} {
		if got := fullFileName(OnlineItem{ID: "17", Title: title}); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	name := fullFileName(OnlineItem{ID: strings.Repeat("1", 300), Title: strings.Repeat("春", 160)})
	if !utf8.ValidString(name) || len(name+".webp") > 255 || filepath.Base(name) != name {
		t.Fatalf("unsafe long name %q", name)
	}
}

func TestExistingFullWallpaperNeedsNoNetwork(t *testing.T) {
	m := NewDownloadManager(nil, t.TempDir(), t.TempDir())
	item := OnlineItem{ID: "42", Title: "页面新标题", Type: 2}
	folder := m.folder(item, "full")
	if err := os.MkdirAll(folder, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"wallpaper_42.png", "42.png", "旧标题_42.png", "页面新标题_42.png"} {
		path := filepath.Join(folder, name)
		if err := os.WriteFile(path, workspaceDownloadPNG(t, 7), 0644); err != nil {
			t.Fatal(err)
		}
		if got, err := m.Fetch(context.Background(), item, "full", nil); err != nil || got != path || m.FullPath(item) != path {
			t.Fatalf("existing %s not reused: %q, %v", name, got, err)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcurrentSameTitleDownloads(t *testing.T) {
	image := workspaceDownloadPNG(t, 7)
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/4668" {
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"detail": map[string]string{"cos_url": s.URL + "/image", "title": "同题"}}})
			return
		}
		_, _ = w.Write(image)
	}))
	defer s.Close()
	c := NewOnlineClient()
	c.BaseURL = s.URL + "/"
	m := NewDownloadManager(c, t.TempDir(), t.TempDir())
	type result struct {
		id, path string
		err      error
	}
	done := make(chan result, 3)
	for _, id := range []string{"11", "12", "11"} {
		go func(id string) {
			path, err := m.Fetch(context.Background(), OnlineItem{ID: id, Type: 2}, "full", nil)
			done <- result{id, path, err}
		}(id)
	}
	for range 3 {
		got := <-done
		if got.err != nil || filepath.Base(got.path) != "同题_"+got.id+".png" {
			t.Fatalf("unexpected download %+v", got)
		}
	}
}
