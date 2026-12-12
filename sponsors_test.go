package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
