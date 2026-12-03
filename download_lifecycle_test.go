package main

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"net/http"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

type onlineRoundTripFunc func(*http.Request) (*http.Response, error)

func (f onlineRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type observedDownloadContext struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
}

func (c *observedDownloadContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func TestDownloadPreviewCancelAndReopen(t *testing.T) {
	var payload bytes.Buffer
	if err := png.Encode(&payload, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	started, closing, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var requests atomic.Int32
	c := NewOnlineClient()
	c.HTTP.Transport = onlineRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if requests.Add(1) == 1 {
			close(started)
			<-r.Context().Done()
			close(closing)
			<-release
			return nil, r.Context().Err()
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(payload.Bytes())), ContentLength: int64(payload.Len())}, nil
	})
	m := NewDownloadManager(c, filepath.Join(t.TempDir(), "cache"), filepath.Join(t.TempDir(), "full"))
	item := OnlineItem{ID: "73", Type: 2, CoverURL: "https://example.test/cover"}
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() { _, err := m.Fetch(ctx, item, "cover", nil); first <- err }()
	<-started
	cancel()
	<-closing
	reopened := &observedDownloadContext{Context: context.Background(), waiting: make(chan struct{})}
	second := make(chan error, 1)
	go func() { _, err := m.Fetch(reopened, item, "cover", nil); second <- err }()
	<-reopened.waiting
	close(release)
	if err := <-first; err == nil {
		t.Fatal("closed preview should cancel")
	}
	if err := <-second; err != nil {
		t.Fatalf("reopened preview should complete: %v", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected a fresh request, got %d", requests.Load())
	}
}
