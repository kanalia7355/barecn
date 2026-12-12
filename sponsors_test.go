package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSponsorsStoreFetchSanitizeAndRender(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"sponsors": [
				{
					"id": "1",
					"name": "Postiz",
					"description": "Agentic social scheduler",
					"url": "https://postiz.com",
					"imageUrl": "https://media.gifs.so/postiz.webp",
					"sponsored": true
				},
				{
					"id": "2",
					"name": "ether.fi",
					"description": "Neobank with AI connector",
					"url": "https://www.ether.fi/ai-connector?utm_source=kitze",
					"imageUrl": "https://media.gifs.so/etherfi.png",
					"sponsored": true
				},
				{
					"id": "3",
					"name": "BadScheme",
					"description": "Should be ignored",
					"url": "javascript:alert(1)",
					"imageUrl": "javascript:alert(2)",
					"sponsored": true
				}
			]
		}`))
	}))
	defer srv.Close()

	store := newSponsorsStore(srv.URL, srv.Client())
	list := store.List(context.Background())
	if len(list) != 2 {
		t.Fatalf("expected 2 valid sponsors, got %d: %+v", len(list), list)
	}
	if list[0].URL != "https://postiz.com?ref=barecn" {
		t.Fatalf("expected ref=barecn on Postiz URL, got %q", list[0].URL)
	}
	if !strings.Contains(list[1].URL, "utm_source=kitze") || !strings.Contains(list[1].URL, "ref=barecn") {
		t.Fatalf("expected existing utm_source preserved alongside ref=barecn, got %q", list[1].URL)
	}

	fullHTML := renderFullSponsorsHTML(list)
	if !strings.Contains(fullHTML, "Supported by good company") || !strings.Contains(fullHTML, "Postiz") || !strings.Contains(fullHTML, "https://www.kitze.io/sponsors?ref=barecn") {
		t.Fatalf("unexpected full sponsors HTML: %s", fullHTML)
	}
	if strings.Contains(fullHTML, "BadScheme") || strings.Contains(fullHTML, "javascript:") {
		t.Fatalf("unsafe scheme leaked into sponsors HTML")
	}

	compactHTML := string(renderCompactSponsorsHTML(list))
	if !strings.Contains(compactHTML, "Supported by Kitze Sponsors") || !strings.Contains(compactHTML, "ether.fi") {
		t.Fatalf("unexpected compact sponsors HTML: %s", compactHTML)
	}
}

func TestSponsorsStoreListWaitsForWarmAsync(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) != 1 {
			t.Error("unexpected duplicate sponsors request")
			return
		}
		close(started)
		<-release
		_, _ = w.Write([]byte(`{"sponsors":[{"name":"Postiz","url":"https://postiz.com"}]}`))
	}))
	defer srv.Close()

	store := newSponsorsStore(srv.URL, srv.Client())
	store.WarmAsync()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("warm-up request did not start")
	}

	result := make(chan []kitzeSponsor, 1)
	go func() { result <- store.List(context.Background()) }()
	select {
	case got := <-result:
		close(release)
		t.Fatalf("List returned before warm-up completed: %+v", got)
	case <-time.After(50 * time.Millisecond):
		close(release)
	}

	select {
	case got := <-result:
		if len(got) != 1 || got[0].Name != "Postiz" {
			t.Fatalf("expected warmed sponsors, got %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("List did not return after warm-up completed")
	}
}

func TestSponsorsStoreRefreshPreservesCacheOnMissingOrNullSponsors(t *testing.T) {
	for _, body := range []string{`{}`, `{"sponsors":null}`} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			defer srv.Close()

			store := newSponsorsStore(srv.URL, srv.Client())
			store.sponsors = []kitzeSponsor{{Name: "Postiz", URL: "https://postiz.com?ref=barecn"}}
			store.fetchedAt = time.Now()
			store.refresh(context.Background())

			got := store.List(context.Background())
			if len(got) != 1 || got[0].Name != "Postiz" {
				t.Fatalf("expected cached sponsors to be preserved, got %+v", got)
			}
		})
	}
}
