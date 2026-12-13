package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

const canonicalOrigin = "https://barecn.kitze.io"

type shadcnRegistry struct {
	Schema   string               `json:"$schema"`
	Name     string               `json:"name"`
	Homepage string               `json:"homepage"`
	Items    []shadcnRegistryItem `json:"items"`
}

type shadcnRegistryFile struct {
	Path    string `json:"path"`
	Content string `json:"content,omitempty"`
	Type    string `json:"type"`
	Target  string `json:"target,omitempty"`
}

type shadcnRegistryItem struct {
	Schema               string               `json:"$schema,omitempty"`
	Name                 string               `json:"name"`
	Type                 string               `json:"type"`
	Title                string               `json:"title,omitempty"`
	Author               string               `json:"author,omitempty"`
	Description          string               `json:"description,omitempty"`
	Categories           []string             `json:"categories,omitempty"`
	RegistryDependencies []string             `json:"registryDependencies,omitempty"`
	Files                []shadcnRegistryFile `json:"files,omitempty"`
	Docs                 string               `json:"docs,omitempty"`
}

func registryBaseURL(r *http.Request) string {
	host := strings.ToLower(strings.TrimSpace(r.Host))
	if strings.HasPrefix(host, "127.0.0.1") || strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "[::1]") {
		return "http://" + r.Host
	}
	return canonicalOrigin
}

func handleRegistry(cssBytes, jsBytes []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD, OPTIONS")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(r.URL.Path, "/r/")
		if !strings.HasSuffix(name, ".json") || strings.Contains(name, "/") {
			http.NotFound(w, r)
			return
		}
		slug := strings.TrimSuffix(name, ".json")
		baseURL := registryBaseURL(r)

		var payload any
		switch slug {
		case "registry":
			items := make([]shadcnRegistryItem, 0, len(catalog)+1)
			items = append(items, shadcnRegistryItem{
				Name:        "barecn",
				Type:        "registry:lib",
				Title:       "barecn Core Runtime & Styles",
				Description: "Zero-React UI runtime (12 KB gz) and compiled Tailwind v4 styles for all barecn primitives.",
				Categories:  []string{"core"},
				Files: []shadcnRegistryFile{
					{Path: "barecn/barecn.min.css", Type: "registry:file", Target: "~/barecn/barecn.min.css"},
					{Path: "barecn/barecn.min.js", Type: "registry:file", Target: "~/barecn/barecn.min.js"},
				},
			})
			for _, c := range catalog {
				items = append(items, shadcnRegistryItem{
					Name:                 c.Slug,
					Type:                 "registry:component",
					Title:                c.Name,
					Description:          c.Description,
					Categories:           []string{c.CategorySlug},
					RegistryDependencies: []string{baseURL + "/r/barecn.json"},
					Files: []shadcnRegistryFile{
						{
							Path:   "barecn/components/" + c.Slug + ".html",
							Type:   "registry:file",
							Target: "~/barecn/components/" + c.Slug + ".html",
						},
					},
				})
			}
			payload = shadcnRegistry{
				Schema:   "https://ui.shadcn.com/schema/registry.json",
				Name:     "barecn",
				Homepage: canonicalOrigin,
				Items:    items,
			}

		case "barecn":
			payload = shadcnRegistryItem{
				Schema:      "https://ui.shadcn.com/schema/registry-item.json",
				Name:        "barecn",
				Type:        "registry:lib",
				Title:       "barecn Core Runtime & Styles",
				Author:      "kitze (https://kitze.io)",
				Description: "Zero-React UI runtime (12 KB gz) and compiled Tailwind v4 stylesheet for all barecn primitives.",
				Categories:  []string{"core"},
				Docs:        `Include <link rel="stylesheet" href="/barecn/barecn.min.css" /> and <script type="module" src="/barecn/barecn.min.js"></script> in your HTML.`,
				Files: []shadcnRegistryFile{
					{
						Path:    "barecn/barecn.min.css",
						Content: string(cssBytes),
						Type:    "registry:file",
						Target:  "~/barecn/barecn.min.css",
					},
					{
						Path:    "barecn/barecn.min.js",
						Content: string(jsBytes),
						Type:    "registry:file",
						Target:  "~/barecn/barecn.min.js",
					},
				},
			}

		default:
			c, _, ok := findComponent(slug)
			if !ok {
				http.NotFound(w, r)
				return
			}
			payload = shadcnRegistryItem{
				Schema:               "https://ui.shadcn.com/schema/registry-item.json",
				Name:                 c.Slug,
				Type:                 "registry:component",
				Title:                c.Name,
				Author:               "kitze (https://kitze.io)",
				Description:          c.Description,
				Categories:           []string{c.CategorySlug},
				RegistryDependencies: []string{baseURL + "/r/barecn.json"},
				Docs:                 canonicalOrigin + "/c/" + c.Slug,
				Files: []shadcnRegistryFile{
					{
						Path:    "barecn/components/" + c.Slug + ".html",
						Content: c.RegistryHTML(),
						Type:    "registry:file",
						Target:  "~/barecn/components/" + c.Slug + ".html",
					},
				},
			}
		}

		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			http.Error(w, "marshal registry json", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		writeBytes(w, r, data, "application/json; charset=utf-8", "public, max-age=300")
	}
}
