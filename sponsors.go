package main

import (
	"context"
	"encoding/json"
	"html"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	defaultSponsorsAPIURL = "https://www.kitze.io/api/sponsors"
	sponsorsLandingURL    = "https://www.kitze.io/sponsors?ref=barecn"
	sponsorsRefTag        = "barecn"
	sponsorsCacheTTL      = 10 * time.Minute
	maxSponsorsBodyBytes  = 1 << 20
)

type kitzeSponsor struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url"`
	ImageURL    string `json:"imageUrl"`
	Sponsored   bool   `json:"sponsored"`
}

type kitzeSponsorsAPIResponse struct {
	Sponsors []kitzeSponsor `json:"sponsors"`
}

type sponsorsStore struct {
	apiURL     string
	httpClient *http.Client
	ttl        time.Duration

	mu        sync.RWMutex
	sponsors  []kitzeSponsor
	fetchedAt time.Time
	inflight  chan struct{}
}

func newSponsorsStore(apiURL string, client *http.Client) *sponsorsStore {
	if strings.TrimSpace(apiURL) == "" {
		apiURL = strings.TrimSpace(os.Getenv("SPONSORS_API_URL"))
	}
	if apiURL == "" {
		apiURL = defaultSponsorsAPIURL
	}
	if client == nil {
		client = &http.Client{Timeout: 4 * time.Second}
	}
	s := &sponsorsStore{
		apiURL:     apiURL,
		httpClient: client,
		ttl:        sponsorsCacheTTL,
	}
	return s
}

func (s *sponsorsStore) WarmAsync() {
	if s.apiURL == "disabled" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.startRefreshLocked(context.Background())
}

func (s *sponsorsStore) List(ctx context.Context) []kitzeSponsor {
	if s.apiURL == "disabled" {
		return nil
	}

	s.mu.Lock()
	if !s.fetchedAt.IsZero() {
		defer s.mu.Unlock()
		if time.Since(s.fetchedAt) >= s.ttl {
			// Stale-while-revalidate: serve cached immediately, refresh in background.
			s.startRefreshLocked(context.Background())
		}
		return s.sponsors
	}

	if s.inflight == nil {
		// First fetch: bounded quick timeout so first page view stays fast.
		fetchCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
		defer cancel()
		s.startRefreshLocked(fetchCtx)
	}
	done := s.inflight
	s.mu.Unlock()

	select {
	case <-done:
	case <-ctx.Done():
		return nil
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sponsors
}

func (s *sponsorsStore) startRefreshLocked(ctx context.Context) {
	if s.inflight != nil {
		return
	}
	s.inflight = make(chan struct{})
	go func() {
		s.refresh(ctx)
		s.mu.Lock()
		close(s.inflight)
		s.inflight = nil
		s.mu.Unlock()
	}()
}

func (s *sponsorsStore) refresh(ctx context.Context) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.apiURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "barecn-docs/1.0 (+https://barecn.kitze.io)")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSponsorsBodyBytes))
	if err != nil {
		return
	}

	var parsed kitzeSponsorsAPIResponse
	if err := json.Unmarshal(body, &parsed); err != nil || parsed.Sponsors == nil {
		return
	}

	clean := make([]kitzeSponsor, 0, len(parsed.Sponsors))
	for _, sp := range parsed.Sponsors {
		name := strings.TrimSpace(sp.Name)
		href := withRefParam(sp.URL, sponsorsRefTag)
		if name == "" || href == "" {
			continue
		}
		clean = append(clean, kitzeSponsor{
			ID:          strings.TrimSpace(sp.ID),
			Name:        name,
			Description: strings.TrimSpace(sp.Description),
			URL:         href,
			ImageURL:    safeHTTPURL(sp.ImageURL),
			Sponsored:   sp.Sponsored,
		})
	}

	s.mu.Lock()
	s.sponsors = clean
	s.fetchedAt = time.Now()
	s.mu.Unlock()
}

func safeHTTPURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return ""
	}
	if u.Host == "" {
		return ""
	}
	return u.String()
}

func withRefParam(raw, ref string) string {
	clean := safeHTTPURL(raw)
	if clean == "" {
		return ""
	}
	u, err := url.Parse(clean)
	if err != nil {
		return ""
	}
	q := u.Query()
	if q.Get("ref") == "" {
		q.Set("ref", ref)
		u.RawQuery = q.Encode()
	}
	return u.String()
}

func renderFullSponsorsHTML(sponsors []kitzeSponsor) string {
	var b strings.Builder
	b.WriteString(`<section id="sponsors" class="section-anchor space-y-5 border-t border-border pt-10" data-spy-title="Sponsors">`)
	b.WriteString(`<div class="flex flex-wrap items-end justify-between gap-3">`)
	b.WriteString(`<div class="space-y-1"><div class="docs-eyebrow">Sponsors</div><h2 class="text-2xl font-bold tracking-tight">Supported by good company</h2></div>`)
	b.WriteString(`<a href="` + sponsorsLandingURL + `" target="_blank" rel="noreferrer" class="btn" data-variant="outline" data-size="sm">Become a sponsor ↗</a>`)
	b.WriteString(`</div>`)

	b.WriteString(`<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">`)
	for _, sp := range sponsors {
		b.WriteString(`<a href="` + html.EscapeString(sp.URL) + `" target="_blank" rel="noopener noreferrer sponsored" class="group flex items-start gap-3 rounded-xl border border-border bg-card p-3.5 no-underline text-foreground transition-colors hover:border-ring">`)
		if sp.ImageURL != "" {
			b.WriteString(`<img src="` + html.EscapeString(sp.ImageURL) + `" alt="` + html.EscapeString(sp.Name) + ` logo" width="36" height="36" loading="lazy" decoding="async" class="size-9 shrink-0 rounded-lg bg-muted/40 object-contain p-0.5" />`)
		} else {
			initial := strings.ToUpper(string([]rune(sp.Name)[0]))
			b.WriteString(`<span class="flex size-9 shrink-0 items-center justify-center rounded-lg border border-border bg-muted text-xs font-bold">` + html.EscapeString(initial) + `</span>`)
		}
		b.WriteString(`<span class="min-w-0 flex-1">`)
		b.WriteString(`<span class="block truncate text-sm font-semibold group-hover:underline underline-offset-4">` + html.EscapeString(sp.Name) + `</span>`)
		if sp.Description != "" {
			b.WriteString(`<span class="mt-0.5 block line-clamp-2 text-xs leading-relaxed text-muted-foreground">` + html.EscapeString(sp.Description) + `</span>`)
		}
		b.WriteString(`</span></a>`)
	}
	b.WriteString(`<a href="` + sponsorsLandingURL + `" target="_blank" rel="noreferrer" class="flex items-center justify-center gap-2 rounded-xl border border-dashed border-border bg-muted/20 p-3.5 text-xs font-medium text-muted-foreground no-underline transition-colors hover:border-ring hover:text-foreground">+ Your brand here ↗</a>`)
	b.WriteString(`</div></section>`)
	return b.String()
}

func renderCompactSponsorsHTML(sponsors []kitzeSponsor) template.HTML {
	var b strings.Builder
	b.WriteString(`<section class="space-y-3 border-t border-border pt-6" aria-label="Sponsors">`)
	b.WriteString(`<div class="flex flex-wrap items-center justify-between gap-2">`)
	b.WriteString(`<span class="docs-eyebrow">Supported by Kitze Sponsors</span>`)
	b.WriteString(`<a href="` + sponsorsLandingURL + `" target="_blank" rel="noreferrer" class="font-mono text-xs text-muted-foreground no-underline hover:text-foreground hover:underline">Become a sponsor ↗</a>`)
	b.WriteString(`</div>`)
	if len(sponsors) > 0 {
		b.WriteString(`<div class="flex flex-wrap gap-2">`)
		for _, sp := range sponsors {
			b.WriteString(`<a href="` + html.EscapeString(sp.URL) + `" target="_blank" rel="noopener noreferrer sponsored" class="inline-flex items-center gap-2 rounded-lg border border-border bg-card px-2.5 py-1.5 text-xs font-medium text-foreground no-underline transition-colors hover:border-ring">`)
			if sp.ImageURL != "" {
				b.WriteString(`<img src="` + html.EscapeString(sp.ImageURL) + `" alt="" width="18" height="18" loading="lazy" decoding="async" class="size-[18px] rounded object-contain" />`)
			}
			b.WriteString(`<span>` + html.EscapeString(sp.Name) + `</span></a>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</section>`)
	return template.HTML(b.String())
}
