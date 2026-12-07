package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestDiscoveryEndpoints(t *testing.T) {
	ctx := context.Background()
	serve := func(t *testing.T, path string, payload map[string]any, data string) *OnlineClient {
		t.Helper()
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var got map[string]any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Error(err)
			}
			if r.URL.Path != path || r.Method != "POST" || !reflect.DeepEqual(payload, got) {
				t.Errorf("unexpected request: %s %s %v", r.Method, r.URL.Path, got)
			}
			fmt.Fprintf(w, `{"code":0,"data":%s}`, data)
		}))
		t.Cleanup(s.Close)
		client := NewOnlineClient()
		client.BaseURL = s.URL + "/"
		return client
	}
	t.Run("category tree root", func(t *testing.T) {
		c := serve(t, "/4697", map[string]any{}, `{"tree":[{"id":0,"children":[{"id":4,"name":"video"}]},{"id":1,"children":[{"id":5,"name":"static"}]}]}`)
		got, err := c.categories(ctx, 2)
		if err != nil || !reflect.DeepEqual(got, []browseCategory{{ID: 5, Name: "static"}}) {
			t.Fatalf("unexpected categories: %v %v", got, err)
		}
	})
	t.Run("banner target identity and video poster", func(t *testing.T) {
		c := serve(t, "/4663", map[string]any{"type": 1., "category_l1_id": 0., "category_l2_id": 0.}, `{"cards":[{"id":"banner","target_content_id":"876523368136960","thumbnail_url":"poster","hero_image_url":"video"},{"target_content_id":12,"target_type":2,"hero_image_url":"image"},{}]}`)
		got, err := c.heroes(ctx, 1)
		if err != nil || len(got) != 2 || got[0].ID != "876523368136960" || got[0].CoverURL != "poster" || got[0].PreviewURL != "video" || got[1].CoverURL != "image" {
			t.Fatalf("unexpected heroes: %v %v", got, err)
		}
	})
	t.Run("static carousel uses hero images", func(t *testing.T) {
		c := serve(t, "/4663", map[string]any{"type": 2., "category_l1_id": 0., "category_l2_id": 0.},
			`{"cards":[{"target_content_id":"7","thumbnail_url":"thumb","hero_image_url":"full"},{"target_content_id":"8","thumbnail_url":"thumb"}]}`)
		got, err := c.heroes(ctx, 2)
		if err != nil || len(got) != 1 || got[0].ID != "7" || got[0].CoverURL != "full" {
			t.Fatalf("unexpected static slides: %v %v", got, err)
		}
	})
	for _, rising := range []bool{false, true} {
		path := "/4891"
		if rising {
			path = "/4892"
		}
		t.Run(path, func(t *testing.T) {
			c := serve(t, path, map[string]any{"type": 2., "limit": 30.}, `{"items":[{"id":"2","type":2},{"id":1,"type":2}]}`)
			got, err := c.rank(ctx, 2, rising)
			if err != nil || len(got) != 2 || got[0].ID != "2" || got[1].ID != "1" {
				t.Fatalf("unexpected rank: %v %v", got, err)
			}
		})
	}
	t.Run("category cursor", func(t *testing.T) {
		c := serve(t, "/4665", map[string]any{"type": 1., "category_l1_id": 5., "category_l2_id": 0., "page_size": 24., "cursor": "next"}, `{"items":[],"has_more":true,"next_cursor":"next"}`)
		got, err := c.categoryPage(ctx, 1, 5, "next")
		if err != nil || got.HasMore {
			t.Fatalf("unexpected page: %v %v", got, err)
		}
	})
	t.Run("separate recommendation lists", func(t *testing.T) {
		c := serve(t, "/4669", map[string]any{"content_id": "42"}, `{"hot_in_category":[{"id":"1"}],"similar_by_tags":[{"id":"3"},{"id":"1"}]}`)
		hot, similar, err := c.related(ctx, "42")
		if err != nil || len(hot) != 1 || len(similar) != 2 || hot[0].ID != "1" || similar[0].ID != "3" {
			t.Fatalf("unexpected related lists: %v %v %v", hot, similar, err)
		}
	})
}

func TestDiscoveryAPIErrors(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"code":1200,"msg":"unavailable"}`)
	}))
	defer s.Close()
	client := NewOnlineClient()
	client.BaseURL = s.URL + "/"
	ctx := context.Background()
	if _, err := client.categories(ctx, 1); err == nil {
		t.Error("missing category error")
	}
	if _, err := client.heroes(ctx, 1); err == nil {
		t.Error("missing hero error")
	}
	if _, err := client.rank(ctx, 1, true); err == nil {
		t.Error("missing ranking error")
	}
	if _, err := client.categoryPage(ctx, 1, 5, ""); err == nil {
		t.Error("missing category page error")
	}
	if _, _, err := client.related(ctx, "42"); err == nil {
		t.Error("missing related error")
	}
}
