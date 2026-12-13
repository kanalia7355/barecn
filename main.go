package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"
)

//go:embed demo/index.html demo/demo.min.css demo/llms.txt demo/llms-full.txt
//go:embed dist/barecn.min.js dist/barecn.min.css dist/kitze-ui.min.js dist/kitze-ui.min.css dist/metrics.json
//go:embed assets/favicon.ico assets/favicon-32x32.png assets/apple-touch-icon.png assets/icon-192.png assets/icon-512.png assets/logo-64.png assets/logo-128.webp assets/site.webmanifest
//go:embed assets/og-home.png assets/og-template.png
//go:embed assets/fonts/SpaceGrotesk-Bold.ttf assets/fonts/SpaceGrotesk-Regular.ttf assets/fonts/JetBrainsMono-Regular.ttf
var assets embed.FS

type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

func hashAsset(fsys fs.FS, filePath string) string {
	data, err := fs.ReadFile(fsys, filePath)
	if err != nil {
		return "0"
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:4])
}

func isBinaryContentType(ctype string) bool {
	return strings.HasPrefix(ctype, "image/") || strings.HasPrefix(ctype, "font/")
}

func writeBytes(w http.ResponseWriter, r *http.Request, data []byte, ctype, cacheControl string) {
	w.Header().Set("Content-Type", ctype)
	if cacheControl != "" {
		w.Header().Set("Cache-Control", cacheControl)
	}
	w.Header().Add("Vary", "Accept-Encoding")

	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}

	if !isBinaryContentType(ctype) && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		gz, err := gzip.NewWriterLevel(w, gzip.BestCompression)
		if err != nil {
			_, _ = w.Write(data)
			return
		}
		defer gz.Close()
		_, _ = gz.Write(data)
		return
	}

	_, _ = w.Write(data)
}

func serveEmbedded(fsys fs.FS, filePath, defaultCC string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		ctype := contentTypeForPath(filePath, data)
		cc := defaultCC
		if r.URL.Query().Get("v") != "" {
			cc = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		writeBytes(w, r, data, ctype, cc)
	}
}

func contentTypeForPath(filePath string, data []byte) string {
	switch strings.ToLower(path.Ext(filePath)) {
	case ".ico":
		return "image/x-icon"
	case ".webp":
		return "image/webp"
	case ".webmanifest":
		return "application/manifest+json; charset=utf-8"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	}
	if ctype := mime.TypeByExtension(path.Ext(filePath)); ctype != "" {
		return ctype
	}
	return http.DetectContentType(data)
}

func normalizeHost(host string) string {
	h := strings.TrimSpace(strings.ToLower(host))
	if parsed, _, err := net.SplitHostPort(h); err == nil {
		h = parsed
	}
	return h
}

func canonicalHostRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			h := normalizeHost(r.Host)
			if h == "basecoat.kitze.io" || h == "basecoat.kitze.fyi" {
				target := canonicalOrigin + r.URL.RequestURI()
				http.Redirect(w, r, target, http.StatusMovedPermanently)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func buildSitemapXML() []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	b.WriteString("  <url>\n    <loc>" + canonicalOrigin + "/</loc>\n    <priority>1.0</priority>\n  </url>\n")
	for _, c := range catalog {
		b.WriteString(fmt.Sprintf("  <url>\n    <loc>%s/c/%s</loc>\n    <priority>0.8</priority>\n  </url>\n", canonicalOrigin, c.Slug))
	}
	b.WriteString("</urlset>\n")
	return []byte(b.String())
}

func buildRobotsTxt() []byte {
	return []byte("User-agent: *\nAllow: /\nSitemap: " + canonicalOrigin + "/sitemap.xml\n")
}

func newHandler() (http.Handler, string, string, error) {
	cssHash := hashAsset(assets, "demo/demo.min.css")
	jsHash := hashAsset(assets, "dist/barecn.min.js")
	metricsHash := hashAsset(assets, "dist/metrics.json")

	rawIndex, err := fs.ReadFile(assets, "demo/index.html")
	if err != nil {
		return nil, "", "", fmt.Errorf("read index.html: %w", err)
	}
	versionedIndex := strings.NewReplacer(
		`href="/demo.min.css"`, `href="/demo.min.css?v=`+cssHash+`"`,
		`src="/dist/barecn.min.js"`, `src="/dist/barecn.min.js?v=`+jsHash+`"`,
		`src="/dist/kitze-ui.min.js"`, `src="/dist/barecn.min.js?v=`+jsHash+`"`,
		`fetch("/dist/metrics.json")`, `fetch("/dist/metrics.json?v=`+metricsHash+`")`,
	).Replace(string(rawIndex))
	indexBytes := []byte(versionedIndex)

	bareCSSBytes, err := fs.ReadFile(assets, "dist/barecn.min.css")
	if err != nil {
		return nil, "", "", fmt.Errorf("read barecn.min.css: %w", err)
	}
	bareJSBytes, err := fs.ReadFile(assets, "dist/barecn.min.js")
	if err != nil {
		return nil, "", "", fmt.Errorf("read barecn.min.js: %w", err)
	}

	tmplPNG, err := fs.ReadFile(assets, "assets/og-template.png")
	if err != nil {
		return nil, "", "", fmt.Errorf("read og-template.png: %w", err)
	}
	boldTTF, err := fs.ReadFile(assets, "assets/fonts/SpaceGrotesk-Bold.ttf")
	if err != nil {
		return nil, "", "", fmt.Errorf("read SpaceGrotesk-Bold.ttf: %w", err)
	}
	regTTF, err := fs.ReadFile(assets, "assets/fonts/SpaceGrotesk-Regular.ttf")
	if err != nil {
		return nil, "", "", fmt.Errorf("read SpaceGrotesk-Regular.ttf: %w", err)
	}
	monoTTF, err := fs.ReadFile(assets, "assets/fonts/JetBrainsMono-Regular.ttf")
	if err != nil {
		return nil, "", "", fmt.Errorf("read JetBrainsMono-Regular.ttf: %w", err)
	}
	og, err := newOGRenderer(tmplPNG, boldTTF, regTTF, monoTTF)
	if err != nil {
		return nil, "", "", err
	}

	sitemapBytes := buildSitemapXML()
	robotsBytes := buildRobotsTxt()
	sponsors := newSponsorsStore("", nil)
	sponsors.WarmAsync()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("/api/sponsors", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		payload, _ := json.Marshal(map[string]any{"sponsors": sponsors.List(r.Context())})
		w.Header().Set("Access-Control-Allow-Origin", "*")
		writeBytes(w, r, payload, "application/json; charset=utf-8", "public, max-age=300")
	})

	// Favicons, manifest, and brand logo assets
	mux.HandleFunc("/favicon.ico", serveEmbedded(assets, "assets/favicon.ico", "public, max-age=86400"))
	mux.HandleFunc("/favicon-32x32.png", serveEmbedded(assets, "assets/favicon-32x32.png", "public, max-age=86400"))
	mux.HandleFunc("/apple-touch-icon.png", serveEmbedded(assets, "assets/apple-touch-icon.png", "public, max-age=86400"))
	mux.HandleFunc("/icon-192.png", serveEmbedded(assets, "assets/icon-192.png", "public, max-age=86400"))
	mux.HandleFunc("/icon-512.png", serveEmbedded(assets, "assets/icon-512.png", "public, max-age=86400"))
	mux.HandleFunc("/logo-64.png", serveEmbedded(assets, "assets/logo-64.png", "public, max-age=86400"))
	mux.HandleFunc("/logo-128.webp", serveEmbedded(assets, "assets/logo-128.webp", "public, max-age=86400"))
	mux.HandleFunc("/site.webmanifest", serveEmbedded(assets, "assets/site.webmanifest", "public, max-age=86400"))

	// SEO, robots & agent specs
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeBytes(w, r, sitemapBytes, "application/xml; charset=utf-8", "public, max-age=3600")
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeBytes(w, r, robotsBytes, "text/plain; charset=utf-8", "public, max-age=3600")
	})
	mux.HandleFunc("/demo.min.css", serveEmbedded(assets, "demo/demo.min.css", "public, max-age=60"))
	mux.HandleFunc("/llms.txt", serveEmbedded(assets, "demo/llms.txt", "public, max-age=300"))
	mux.HandleFunc("/llms-full.txt", serveEmbedded(assets, "demo/llms-full.txt", "public, max-age=300"))

	// Dynamic & static OpenGraph images (/og/home.png + /og/{slug}.png)
	mux.HandleFunc("/og/home.png", serveEmbedded(assets, "assets/og-home.png", "public, max-age=86400"))
	mux.HandleFunc("/og/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/og/")
		if !strings.HasSuffix(name, ".png") || strings.Contains(name, "/") {
			http.NotFound(w, r)
			return
		}
		slug := strings.TrimSuffix(name, ".png")
		c, _, ok := findComponent(slug)
		if !ok {
			http.NotFound(w, r)
			return
		}
		pngBytes, etag, err := og.Render(c)
		if err != nil {
			http.Error(w, "render og image", http.StatusInternalServerError)
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeBytes(w, r, pngBytes, "image/png", "public, max-age=86400")
	})

	// shadcn Registry endpoints (/r/registry.json, /r/barecn.json, /r/{slug}.json)
	mux.HandleFunc("/r/", handleRegistry(bareCSSBytes, bareJSBytes))

	// Individual component pages (/c/{slug})
	mux.HandleFunc("/c/", handleComponentPage(cssHash, jsHash, metricsHash, sponsors))

	// Compiled dist assets
	mux.HandleFunc("/dist/", func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if !strings.HasPrefix(clean, "dist/") || strings.Contains(clean, "..") {
			http.NotFound(w, r)
			return
		}
		serveEmbedded(assets, clean, "public, max-age=60")(w, r)
	})

	// Home page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rendered := strings.Replace(string(indexBytes), "<!-- BARECN_SPONSORS -->", renderFullSponsorsHTML(sponsors.List(r.Context())), 1)
		writeBytes(w, r, []byte(rendered), "text/html; charset=utf-8", "public, max-age=60, must-revalidate")
	})

	return canonicalHostRedirect(mux), cssHash, jsHash, nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	handler, cssHash, jsHash, err := newHandler()
	if err != nil {
		log.Fatalf("init server: %v", err)
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	log.Printf("barecn listening on :%s (css=%s js=%s components=%d)", port, cssHash, jsHash, len(catalog))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
	<-shutdownDone
}
