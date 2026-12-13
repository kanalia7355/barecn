package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutesAndAssets(t *testing.T) {
	h, _, _, err := newHandler()
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}

	t.Run("home page", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/", nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`<link rel="canonical" href="https://barecn.kitze.io/"`,
			`content="https://barecn.kitze.io/og/home.png"`,
			`href="/favicon.ico"`,
			`src="/logo-64.png"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET / missing %q", want)
			}
		}
	})

	t.Run("component pages", func(t *testing.T) {
		for _, c := range catalog {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/c/"+c.Slug, nil)
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET /c/%s status = %d, want 200", c.Slug, rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "https://barecn.kitze.io/og/"+c.Slug+".png") {
				t.Errorf("/c/%s missing og:image URL", c.Slug)
			}
			if !strings.Contains(body, "npx shadcn@latest add https://barecn.kitze.io/r/"+c.Slug+".json") {
				t.Errorf("/c/%s missing shadcn CLI command", c.Slug)
			}
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/c/does-not-exist", nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET /c/does-not-exist status = %d, want 404", rec.Code)
		}
	})

	t.Run("OG images 1200x630 PNG", func(t *testing.T) {
		checkPNG := func(path string) string {
			t.Helper()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io"+path, nil)
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
				t.Errorf("GET %s Content-Type = %q, want image/png", path, ct)
			}
			img, err := png.Decode(bytes.NewReader(rec.Body.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG %s: %v", path, err)
			}
			if img.Bounds().Dx() != 1200 || img.Bounds().Dy() != 630 {
				t.Errorf("%s dimensions = %dx%d, want 1200x630", path, img.Bounds().Dx(), img.Bounds().Dy())
			}
			return rec.Header().Get("ETag")
		}

		checkPNG("/og/home.png")
		etag := checkPNG("/og/responsive-dialog.png")
		if etag == "" {
			t.Errorf("/og/responsive-dialog.png missing ETag header")
		}
		checkPNG("/og/responsive-segmented-control.png")

		// Verify ETag 304 conditional cache hit
		rec304 := httptest.NewRecorder()
		req304 := httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/og/responsive-dialog.png", nil)
		req304.Header.Set("If-None-Match", etag)
		h.ServeHTTP(rec304, req304)
		if rec304.Code != http.StatusNotModified {
			t.Errorf("conditional GET /og/responsive-dialog.png = %d, want 304", rec304.Code)
		}
	})

	t.Run("shadcn registry JSON", func(t *testing.T) {
		// Master registry
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/r/registry.json", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /r/registry.json status = %d", rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("missing CORS header on /r/registry.json")
		}
		var reg shadcnRegistry
		if err := json.Unmarshal(rec.Body.Bytes(), &reg); err != nil {
			t.Fatalf("unmarshal registry.json: %v", err)
		}
		if reg.Name != "barecn" || reg.Homepage != "https://barecn.kitze.io" {
			t.Errorf("unexpected registry metadata: %+v", reg)
		}
		if len(reg.Items) != len(catalog)+1 {
			t.Errorf("registry items = %d, want %d", len(reg.Items), len(catalog)+1)
		}

		// Base barecn item
		recBase := httptest.NewRecorder()
		h.ServeHTTP(recBase, httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/r/barecn.json", nil))
		if recBase.Code != http.StatusOK {
			t.Fatalf("GET /r/barecn.json status = %d", recBase.Code)
		}
		var baseItem shadcnRegistryItem
		if err := json.Unmarshal(recBase.Body.Bytes(), &baseItem); err != nil {
			t.Fatalf("unmarshal barecn.json: %v", err)
		}
		if len(baseItem.Files) != 2 || len(baseItem.Files[0].Content) == 0 || len(baseItem.Files[1].Content) == 0 {
			t.Errorf("barecn.json files invalid: %d", len(baseItem.Files))
		}

		// Every component item
		for _, c := range catalog {
			recItem := httptest.NewRecorder()
			h.ServeHTTP(recItem, httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/r/"+c.Slug+".json", nil))
			if recItem.Code != http.StatusOK {
				t.Fatalf("GET /r/%s.json status = %d", c.Slug, recItem.Code)
			}
			var item shadcnRegistryItem
			if err := json.Unmarshal(recItem.Body.Bytes(), &item); err != nil {
				t.Fatalf("unmarshal /r/%s.json: %v", c.Slug, err)
			}
			if item.Name != c.Slug || len(item.Files) == 0 || len(item.RegistryDependencies) == 0 {
				t.Errorf("invalid registry item %s: %+v", c.Slug, item)
			}
		}
	})

	t.Run("sitemap, robots, llms, favicons", func(t *testing.T) {
		for _, p := range []string{
			"/sitemap.xml",
			"/robots.txt",
			"/llms.txt",
			"/llms-full.txt",
			"/favicon.ico",
			"/favicon-32x32.png",
			"/apple-touch-icon.png",
			"/icon-192.png",
			"/icon-512.png",
			"/logo-64.png",
			"/logo-128.webp",
			"/site.webmanifest",
			"/dist/barecn.min.js",
			"/dist/barecn.min.css",
			"/dist/kitze-ui.min.js",
			"/dist/kitze-ui.min.css",
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io"+p, nil))
			if rec.Code != http.StatusOK || rec.Body.Len() == 0 {
				t.Errorf("GET %s status=%d bytes=%d", p, rec.Code, rec.Body.Len())
			}
		}

		recSm := httptest.NewRecorder()
		h.ServeHTTP(recSm, httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/sitemap.xml", nil))
		sm := recSm.Body.String()
		if !strings.Contains(sm, "https://barecn.kitze.io/c/responsive-dialog") {
			t.Errorf("sitemap.xml missing /c/responsive-dialog")
		}
	})

	t.Run("canonical 301 redirect from legacy hosts", func(t *testing.T) {
		for _, legacyHost := range []string{"basecoat.kitze.io", "basecoat.kitze.fyi"} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "https://"+legacyHost+"/c/responsive-dialog?foo=1", nil)
			req.Host = legacyHost
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusMovedPermanently {
				t.Errorf("host %s status = %d, want 301", legacyHost, rec.Code)
			}
			wantLoc := "https://barecn.kitze.io/c/responsive-dialog?foo=1"
			if got := rec.Header().Get("Location"); got != wantLoc {
				t.Errorf("host %s Location = %q, want %q", legacyHost, got, wantLoc)
			}

			// Health endpoint must NOT redirect
			recHealth := httptest.NewRecorder()
			reqHealth := httptest.NewRequest(http.MethodGet, "https://"+legacyHost+"/api/health", nil)
			reqHealth.Host = legacyHost
			h.ServeHTTP(recHealth, reqHealth)
			if recHealth.Code != http.StatusOK {
				t.Errorf("host %s /api/health = %d, want 200", legacyHost, recHealth.Code)
			}
		}
	})

	t.Run("405 method not allowed sets Allow header", func(t *testing.T) {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, "https://barecn.kitze.io/c/responsive-dialog", nil))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s /c/responsive-dialog status = %d, want 405", method, rec.Code)
			}
			if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
				t.Errorf("%s /c/responsive-dialog Allow = %q, want %q", method, got, "GET, HEAD")
			}

			recReg := httptest.NewRecorder()
			h.ServeHTTP(recReg, httptest.NewRequest(method, "https://barecn.kitze.io/r/registry.json", nil))
			if recReg.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s /r/registry.json status = %d, want 405", method, recReg.Code)
			}
			if got := recReg.Header().Get("Allow"); got != "GET, HEAD, OPTIONS" {
				t.Errorf("%s /r/registry.json Allow = %q, want %q", method, got, "GET, HEAD, OPTIONS")
			}
		}
	})

	t.Run("catalog snippets are complete, accessible, and properly labeled", func(t *testing.T) {
		for _, c := range catalog {
			if c.SnippetTag != "" && strings.Contains(c.SnippetTag, ">...<") {
				t.Errorf("component %s has placeholder-only SnippetTag: %s", c.Slug, c.SnippetTag)
			}
		}

		// RadioGroup inputs must have distinct values
		rg, _, ok := findComponent("radio-group")
		if !ok {
			t.Fatal("radio-group not found")
		}
		if !strings.Contains(rg.SnippetAttr, `value="hobby"`) || !strings.Contains(rg.SnippetAttr, `value="pro"`) {
			t.Errorf("radio-group snippet missing explicit values: %s", rg.SnippetAttr)
		}

		// Input snippet must include accessible label
		inp, _, ok := findComponent("input")
		if !ok {
			t.Fatal("input not found")
		}
		if !strings.Contains(inp.SnippetAttr, `aria-label=`) {
			t.Errorf("input snippet missing aria-label: %s", inp.SnippetAttr)
		}

		// PageHeader snippet button must have explicit type="button"
		hdr, _, ok := findComponent("scrolling-header")
		if !ok {
			t.Fatal("scrolling-header not found")
		}
		if strings.Contains(hdr.SnippetAttr, `<button class="btn"`) {
			t.Errorf("scrolling-header snippet button missing type=button")
		}

		// JS-only component pages render "Copy JS", HTML pages render "Copy HTML", and sidebar includes .Name
		for _, tc := range []struct {
			slug      string
			wantLabel string
		}{
			{"ui-alert", "Copy JS"},
			{"toast", "Copy JS"},
			{"responsive-dialog", "Copy HTML"},
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://barecn.kitze.io/c/"+tc.slug, nil))
			body := rec.Body.String()
			if !strings.Contains(body, tc.wantLabel) {
				t.Errorf("/c/%s missing expected copy button label %q", tc.slug, tc.wantLabel)
			}
			if !strings.Contains(body, `data-search-text="ResponsiveDropdownMenu `) {
				t.Errorf("/c/%s sidebar missing canonical component Name in data-search-text", tc.slug)
			}
			if !strings.Contains(body, `role="group" aria-label="Package runner"`) {
				t.Errorf("/c/%s package runner missing accessible button group semantics", tc.slug)
			}
		}
	})
}
