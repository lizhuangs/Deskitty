package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestWallpaperInfoLocalizesMetadataAndPreservesTitle(t *testing.T) {
	previous := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(previous) })
	setLanguage("ko")
	var manager *DownloadManager
	info := manager.wallpaperInfo(context.Background(), OnlineItem{Title: "未知", ID: "未下载"})
	if info.Size != "알 수 없음" || info.Downloaded != "다운로드하지 않음" {
		t.Fatalf("unexpected localized metadata: %+v", info)
	}
	if info.Title != "未知" || info.ID != "未下载" {
		t.Fatalf("wallpaper data changed during localization: %+v", info)
	}
}

func TestWallpaperInfoReadsDownloadedOriginal(t *testing.T) {
	for _, oldDirectory := range []bool{false, true} {
		m := NewDownloadManager(nil, t.TempDir(), t.TempDir())
		item := OnlineItem{ID: "42", Type: 2, Title: "小楼", Width: 480, Height: 270}
		dir := m.folder(item, "full")
		if oldDirectory {
			dir = t.TempDir()
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "小楼_42.png")
		payload := workspaceDownloadPNG(t, 7)
		if err := os.WriteFile(path, payload, 0644); err != nil {
			t.Fatal(err)
		}
		stamp := time.Date(2026, 2, 10, 12, 30, 5, 0, time.Local)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		var known []string
		if oldDirectory {
			known = append(known, path)
		}
		got := m.wallpaperInfo(context.Background(), item, known...)
		want := wallpaperInfoData{Title: "小楼", ID: "42", Size: mediaSizeLabel(int64(len(payload))), Resolution: "3×3", Downloaded: stamp.Format(time.DateTime)}
		if got != want {
			t.Fatalf("old=%v: got %+v want %+v", oldDirectory, got, want)
		}
	}
}

func TestWallpaperInfoRemoteOriginal(t *testing.T) {
	var detail, head atomic.Int32
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/4668":
			detail.Add(1)
			fmt.Fprintf(w, `{"code":0,"data":{"detail":{"title":"云","width":3840,"height":2160,"resolutions":{"url_4k":"%s/4k?key=1"}}}}`, s.URL)
		case r.Method == http.MethodHead && r.URL.RequestURI() == "/4k?key=1":
			head.Add(1)
			w.Header().Set("Content-Length", "1200000")
		default:
			t.Errorf("unexpected media request: %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	c := NewOnlineClient()
	c.BaseURL = s.URL + "/"
	m := NewDownloadManager(c, t.TempDir(), t.TempDir())
	got := m.wallpaperInfo(context.Background(), OnlineItem{ID: "7", Title: "风", Type: 1, Width: 320, Height: 180})
	want := wallpaperInfoData{Title: "云", ID: "7", Size: "1.20 MB", Resolution: "3840×2160", Downloaded: "未下载"}
	if got != want || head.Load() != 1 || detail.Load() != 1 {
		t.Fatalf("got %+v, expected %+v, head=%d detail=%d", got, want, head.Load(), detail.Load())
	}
}

func TestWallpaperInfoUnavailableSize(t *testing.T) {
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer s.Close()
	c := NewOnlineClient()
	c.BaseURL = s.URL + "/"
	m := NewDownloadManager(c, t.TempDir(), t.TempDir())
	got := m.wallpaperInfo(context.Background(), OnlineItem{ID: "8", Title: "星空", Type: 2})
	want := wallpaperInfoData{ID: "8", Title: "星空", Resolution: "未知", Size: "未知", Downloaded: "未下载"}
	if got != want || hits.Load() != 1 {
		t.Fatalf("unexpected fallback: %+v, requests=%d", got, hits.Load())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m.wallpaperInfo(ctx, OnlineItem{ID: "8"})
	if hits.Load() != 1 {
		t.Fatal("canceled query contacted server")
	}
}
