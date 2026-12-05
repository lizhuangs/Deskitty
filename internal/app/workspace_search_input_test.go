package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
)

func TestSearchInputCompositionAndSuggestion(t *testing.T) {
	queries := make(chan string, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/4670" {
			_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
			return
		}
		var b struct{ Query string }
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			t.Error(err)
			return
		}
		queries <- b.Query
		_, _ = w.Write([]byte(`{"code":0,"data":{"suggestions":[{"source_text":"山水"},{"source_text":"山谷"},{"source_text":"山村"},{"source_text":"山居"},{"source_text":"山间"},{"source_text":"山河"}]}}`))
	}))
	defer srv.Close()
	g := workspaceTestGallery(t)
	g.client = &OnlineClient{BaseURL: srv.URL + "/", HTTP: srv.Client()}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "壁纸搜索", gfx.PointerButtonPrimary)
	if err := driver.Compose("shan"); err != nil {
		t.Fatal(err)
	}
	select {
	case query := <-queries:
		t.Fatalf("IME composition triggered query %q", query)
	case <-time.After(suggestionDelay + 70*time.Millisecond):
	}
	if err := driver.Key(gfx.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if g.searchPage != nil {
		t.Fatal("confirming IME composition submitted the search")
	}
	if err := driver.SelectText(0, 4); err != nil {
		t.Fatal(err)
	}
	if err := driver.Type("山"); err != nil {
		t.Fatal(err)
	}
	if err := driver.Type("景"); err != nil {
		t.Fatal(err)
	}
	waitWorkspace(t, driver, func() bool { return len(g.searchBox.suggestions) > 0 })
	if n := len(g.searchBox.suggestions); n != 5 {
		t.Fatalf("suggestions = %d", n)
	}
	if n := len(queries); n != 1 {
		t.Fatalf("request count = %d", n)
	}
	if q := <-queries; q != "山景" {
		t.Fatalf("query = %q", q)
	}
	if err := driver.ClickButton(910, 620, gfx.PointerButtonPrimary); err != nil {
		t.Fatal(err)
	}
	if len(g.searchBox.suggestions) != 0 {
		t.Fatal("outside click left suggestions open")
	}
	clickGalleryControl(t, driver, "壁纸搜索", gfx.PointerButtonPrimary)
	waitWorkspace(t, driver, func() bool { return len(g.searchBox.suggestions) > 0 })
	clickGalleryControl(t, driver, "山水", gfx.PointerButtonPrimary)
	if g.searchPage == nil || g.searchPage.query != "山水" || g.searchBox.field.Text() != "山水" || len(g.searchBox.suggestions) != 0 {
		t.Fatal("suggestion was not submitted to search")
	}
	clickGalleryControl(t, driver, "清除搜索", gfx.PointerButtonPrimary)
	if g.searchBox.field.Text() != "" {
		t.Fatalf("clear retained %q", g.searchBox.field.Text())
	}
	if err := driver.Type("云海"); err != nil {
		t.Fatal(err)
	}
	if err := driver.Key(gfx.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if g.searchPage.query != "云海" {
		t.Fatalf("enter query = %q", g.searchPage.query)
	}
	clickGalleryControl(t, driver, "清除搜索", gfx.PointerButtonPrimary)
	if err := driver.Type(" 星空 "); err != nil {
		t.Fatal(err)
	}
	clickGalleryControl(t, driver, "搜索", gfx.PointerButtonPrimary)
	if g.searchPage.query != "星空" {
		t.Fatalf("button query = %q", g.searchPage.query)
	}
}

func TestSearchInputCancelsPendingSuggestion(t *testing.T) {
	started, cancelled := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/4670" {
			http.NotFound(w, r)
			return
		}
		var b struct{ Query string }
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			t.Error(err)
			return
		}
		close(started)
		<-r.Context().Done()
		close(cancelled)
	}))
	defer srv.Close()
	g := workspaceTestGallery(t)
	defer g.clearSearchInput()
	g.client = &OnlineClient{BaseURL: srv.URL + "/", HTTP: srv.Client()}
	driver := workspaceTestDriver(t, g)
	clickGalleryControl(t, driver, "壁纸搜索", gfx.PointerButtonPrimary)
	if err := driver.Type("壁纸"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("missing suggestion request")
	}
	clickGalleryControl(t, driver, "清除搜索", gfx.PointerButtonPrimary)
	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("suggestion request was not cancelled")
	}
	if g.searchPage != nil || len(g.searchBox.suggestions) != 0 {
		t.Fatal("clear opened search or left suggestions")
	}
}
