package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOnlineRecommendationContinuesAfterVisibleExposure(t *testing.T) {
	batch := 0
	var actions []int
	var reported []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/4682" {
			var body struct {
				IDs    []string `json:"content_ids"`
				Action int      `json:"action"`
				Scene  int      `json:"scene"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				return
			}
			if body.Scene != 1 || r.Header.Get("X-Guid") == "" {
				t.Error("recommendation context missing")
			}
			actions = append(actions, body.Action)
			reported = append(reported, body.IDs...)
			if body.Action == 7 {
				batch++
			}
			_, _ = w.Write([]byte(`{"code":0}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": OnlinePage{Items: []OnlineItem{{ID: fmt.Sprint(batch + 1), Title: "visible wallpaper"}, {ID: "unseen", Title: "prefetched wallpaper"}}, HasMore: false}})
	}))
	defer server.Close()
	c := NewOnlineClient()
	c.BaseURL = server.URL + "/"
	for n := 1; n <= 3; n++ {
		p, err := c.List(context.Background(), 2, "")
		if err != nil {
			t.Fatal(err)
		}
		if p.Items[0].ID != fmt.Sprint(n) || p.HasMore {
			t.Fatalf("unexpected recommendation batch: %+v", p)
		}
		if n < 3 {
			if err = c.ReportExposures(context.Background(), []string{p.Items[0].ID, p.Items[0].ID}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if fmt.Sprint(actions) != "[5 7 5 7]" || fmt.Sprint(reported) != "[1 1 2 2]" {
		t.Fatalf("unexpected exposure actions=%v ids=%v", actions, reported)
	}
}
