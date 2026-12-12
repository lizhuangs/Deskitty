package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

func TestNativeDiscoveryDetailVideoPlayback(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DESKTOP") != "1" {
		t.Skip("requires an interactive Windows desktop")
	}
	clip := sampleVideo(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/preview.mp4" {
			http.ServeFile(w, r, clip)
			return
		}
		var data any
		if r.URL.Path == "/4668" {
			var request map[string]string
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			data = map[string]any{"detail": OnlineItem{ID: request["content_id"], Title: "Inline video", Type: 1, PreviewURL: "http://" + r.Host + "/preview.mp4"}}
		} else {
			data = map[string]any{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": data})
	}))
	defer server.Close()
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: server.URL + "/", HTTP: server.Client()}
	g.downloads = NewDownloadManager(g.client, t.TempDir(), t.TempDir())
	g.tab = 1
	startPlayers := activePreviewPlayers.Load()
	var playbackErr error
	err := app.RunApplication(func(application *app.Application) error {
		g.application = application
		g.openDiscoveryDetail(OnlineItem{ID: "42", Title: "Inline video", Type: 1})
		window, err := ui.OpenWindow(application, app.Config{Title: "Deskitty Inline Video Test", Width: 480, Height: 340, WindowMode: app.WindowNotification, Invalidator: &g.wake}, ui.PageConfig{View: func(c ui.C) {
			if g.detailPage != nil {
				g.discoveryDetailPage(c)
			}
		}})
		if err != nil {
			g.leaveDiscoveryDetails()
			return err
		}
		deadline, cancel := context.WithTimeout(g.lifetime, 12*time.Second)
		switches := 0
		var poll func()
		poll = func() {
			page := g.detailPage
			playing := page.player != nil && page.player.Playing() && page.player.Position() > 0
			if !playing && deadline.Err() == nil && page.videoError == "" {
				application.PostAfter(100*time.Millisecond, poll)
				return
			}
			if !playing {
				playbackErr = fmt.Errorf("inline preview did not advance: %s", page.videoError)
			} else if switches < 4 {
				switches++
				g.openDiscoveryDetail(OnlineItem{ID: fmt.Sprint(42 + switches), Title: "Inline video", Type: 1})
				application.PostAfter(100*time.Millisecond, poll)
				return
			}
			cancel()
			g.leaveDiscoveryDetails()
			window.Close()
		}
		application.PostAfter(100*time.Millisecond, poll)
		return nil
	})
	if err != nil || playbackErr != nil || activePreviewPlayers.Load() != startPlayers {
		t.Fatalf("inline playback: window=%v playback=%v remaining players=%d", err, playbackErr, activePreviewPlayers.Load()-startPlayers)
	}
}
