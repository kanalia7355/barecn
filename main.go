package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"
)

//go:embed demo/index.html demo/demo.min.css demo/llms.txt demo/llms-full.txt dist/kitze-ui.min.js dist/kitze-ui.min.css dist/metrics.json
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

	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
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
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		ctype := mime.TypeByExtension(path.Ext(filePath))
		if ctype == "" {
			ctype = http.DetectContentType(data)
		}
		cc := defaultCC
		if r.URL.Query().Get("v") != "" {
			cc = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		writeBytes(w, r, data, ctype, cc)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	cssHash := hashAsset(assets, "demo/demo.min.css")
	jsHash := hashAsset(assets, "dist/kitze-ui.min.js")
	metricsHash := hashAsset(assets, "dist/metrics.json")

	rawIndex, err := fs.ReadFile(assets, "demo/index.html")
	if err != nil {
		log.Fatalf("read index.html: %v", err)
	}
	versionedIndex := strings.NewReplacer(
		`href="/demo.min.css"`, `href="/demo.min.css?v=`+cssHash+`"`,
		`src="/dist/kitze-ui.min.js"`, `src="/dist/kitze-ui.min.js?v=`+jsHash+`"`,
		`fetch("/dist/metrics.json")`, `fetch("/dist/metrics.json?v=`+metricsHash+`")`,
	).Replace(string(rawIndex))
	indexBytes := []byte(versionedIndex)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("/demo.min.css", serveEmbedded(assets, "demo/demo.min.css", "public, max-age=60"))
	mux.HandleFunc("/llms.txt", serveEmbedded(assets, "demo/llms.txt", "public, max-age=300"))
	mux.HandleFunc("/llms-full.txt", serveEmbedded(assets, "demo/llms-full.txt", "public, max-age=300"))

	mux.HandleFunc("/dist/", func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if !strings.HasPrefix(clean, "dist/") || strings.Contains(clean, "..") {
			http.NotFound(w, r)
			return
		}
		serveEmbedded(assets, clean, "public, max-age=60")(w, r)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeBytes(w, r, indexBytes, "text/html; charset=utf-8", "public, max-age=60, must-revalidate")
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	log.Printf("kitze-ui-basecoat listening on :%s (css=%s js=%s)", port, cssHash, jsHash)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
