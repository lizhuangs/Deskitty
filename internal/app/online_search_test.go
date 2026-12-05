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

func TestOnlineSearchRequests(t *testing.T) {
	for _, tc := range []struct {
		name   string
		kind   int
		types  []int
		only4K bool
		cursor string
		total  string
		more   bool
	}{
		{"all types", 0, []int{1, 2}, false, "", "42", true},
		{"dynamic next page", 1, []int{1}, true, "next", `"42"`, false},
		{"static only", 2, []int{2}, false, "", `"42"`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Query    string `json:"query"`
					Types    []int  `json:"types"`
					Cursor   string `json:"cursor"`
					Only4K   bool   `json:"only_4k"`
					PageSize int    `json:"page_size"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if r.URL.Path != "/4671" || body.Query != "test" || body.Cursor != tc.cursor || body.PageSize != 20 || body.Only4K != tc.only4K || !reflect.DeepEqual(body.Types, tc.types) {
					t.Errorf("unexpected request %s %+v", r.URL.Path, body)
				}
				fmt.Fprintf(w, `{"code":0,"data":{"total":%s,"items":[{"id":"42","type":1},{"id":"42","type":1}],"next_cursor":"next","has_more":true}}`, tc.total)
			}))
			defer s.Close()
			client := NewOnlineClient()
			client.BaseURL = s.URL + "/"
			data, err := client.search(context.Background(), " test ", tc.kind, tc.only4K, tc.cursor)
			if err != nil || data.Total != 42 || len(data.Items) != 1 || data.Items[0].ID != "42" || data.NextCursor != "next" || data.HasMore != tc.more {
				t.Fatalf("unexpected result %+v %v", data, err)
			}
		})
	}
}

func TestOnlineSearchSuggestions(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || r.URL.Path != "/4670" || body["query"] != "test" {
			t.Errorf("unexpected request %v %s %v", body, r.URL.Path, err)
		}
		fmt.Fprint(w, `{"code":0,"data":{"suggestions":[{"source_text":" first "},{"source_text":"second"},{"source_text":"first"},{}]}}`)
	}))
	defer s.Close()
	client := NewOnlineClient()
	client.BaseURL = s.URL + "/"
	got, err := client.suggest(context.Background(), " test ")
	if err != nil || !reflect.DeepEqual(got, []string{"first", "second"}) {
		t.Fatalf("unexpected suggestions %v %v", got, err)
	}
}

func TestOnlineSearchErrors(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/4671" {
			fmt.Fprint(w, `{"code":0,"data":{"total":"-1"}}`)
		} else {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		}
	}))
	defer s.Close()
	client := NewOnlineClient()
	client.BaseURL = s.URL + "/"
	ctx := context.Background()
	if _, err := client.search(ctx, "test", 1, false, ""); err == nil {
		t.Error("invalid total accepted")
	}
	if _, err := client.suggest(ctx, "test"); err == nil {
		t.Error("missing request error")
	}
}
