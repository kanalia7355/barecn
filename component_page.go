package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
)

type componentPageData struct {
	Component    Component
	Groups       []CategoryGroup
	Prev         *Component
	Next         *Component
	CSSHash      string
	JSHash       string
	MetricsHash  string
	BotSpecJSON  template.JS
	SnippetJSON  template.JS
	PreviewHTML  template.HTML
	DemoScript   template.JS
	SponsorsHTML template.HTML
}

var componentPageTmpl = template.Must(template.New("component").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>{{.Component.Name}} — barecn</title>
  <meta name="description" content="{{.Component.Description}}" />
  <link rel="canonical" href="https://barecn.kitze.io/c/{{.Component.Slug}}" />

  <meta property="og:type" content="website" />
  <meta property="og:site_name" content="barecn" />
  <meta property="og:title" content="{{.Component.Name}} — barecn" />
  <meta property="og:description" content="{{.Component.Description}}" />
  <meta property="og:url" content="https://barecn.kitze.io/c/{{.Component.Slug}}" />
  <meta property="og:image" content="https://barecn.kitze.io/og/{{.Component.Slug}}.png" />
  <meta property="og:image:width" content="1200" />
  <meta property="og:image:height" content="630" />
  <meta property="og:image:alt" content="{{.Component.Name}} — barecn zero-React UI primitive" />

  <meta name="twitter:card" content="summary_large_image" />
  <meta name="twitter:title" content="{{.Component.Name}} — barecn" />
  <meta name="twitter:description" content="{{.Component.Description}}" />
  <meta name="twitter:image" content="https://barecn.kitze.io/og/{{.Component.Slug}}.png" />

  <link rel="icon" href="/favicon.ico" sizes="any" />
  <link rel="icon" type="image/png" sizes="32x32" href="/favicon-32x32.png" />
  <link rel="apple-touch-icon" sizes="180x180" href="/apple-touch-icon.png" />
  <link rel="manifest" href="/site.webmanifest" />
  <meta name="theme-color" content="#09090b" />

  <link rel="stylesheet" href="/demo.min.css?v={{.CSSHash}}" />
  <script>
    (function () {
      try {
        var saved = localStorage.getItem("barecn-theme") || localStorage.getItem("kitze-theme");
        var dark = saved ? saved === "dark" : window.matchMedia("(prefers-color-scheme: dark)").matches;
        document.documentElement.classList.toggle("dark", dark);
      } catch (e) {}
    })();
  </script>
</head>
<body class="min-h-screen bg-background text-foreground antialiased">
  <div class="flex min-h-screen w-full">
    <!-- Persistent Left Sidebar -->
    <aside id="desktop-sidebar" class="docs-sidebar hidden md:flex md:flex-col sticky top-0 h-dvh shrink-0" aria-label="Primary documentation navigation">
      <div class="flex flex-col gap-4 border-b border-border/70 px-4 pt-5 pb-4">
        <div class="flex items-center justify-between gap-2">
          <a href="/" class="flex items-center gap-3 no-underline text-foreground">
            <img src="/logo-64.png" alt="barecn logo" width="36" height="36" class="size-9 rounded-lg shrink-0" />
            <span class="min-w-0">
              <span class="block text-sm font-bold tracking-tight leading-tight">barecn</span>
              <span class="block font-mono text-[10px] text-muted-foreground tracking-wide">ZERO-REACT · SHADCN REGISTRY</span>
            </span>
          </a>
        </div>

        <div class="flex items-center justify-between gap-2 rounded-md border border-border bg-background/70 px-2.5 py-1.5 font-mono text-[11px]">
          <span class="flex items-center gap-1.5 text-muted-foreground">
            <span class="size-1.5 rounded-full bg-emerald-500"></span>
            <span>Runtime</span>
          </span>
          <span class="font-semibold text-foreground" id="sidebar-bundle-badge">13.1 KB gz</span>
        </div>

        <div class="flex items-center gap-1.5">
          <div class="docs-sidebar-search flex-1">
            <svg class="pointer-events-none absolute left-2.5 size-3.5 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
            <input type="text" id="sidebar-filter" placeholder="Find a component…" aria-label="Filter components" autocomplete="off" />
            <button type="button" id="sidebar-filter-clear" hidden aria-label="Clear filter" class="absolute right-1.5 rounded p-1 text-muted-foreground hover:text-foreground">
              <svg class="size-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>
            </button>
          </div>
          <button type="button" class="btn shrink-0" data-variant="outline" data-size="sm" data-bare-open="spotlight" title="Open Command Palette (⌘K)" aria-label="Open Command Palette">
            <kbd class="kbd text-[10px]">⌘K</kbd>
          </button>
        </div>
      </div>

      <div id="sidebar-nav-tree" class="flex-1 overflow-y-auto px-3 py-3 space-y-4">
        <nav aria-label="Getting Started" class="space-y-0.5">
          <div class="px-2 pb-1 text-[10px] font-mono font-semibold uppercase tracking-wider text-muted-foreground">Getting Started</div>
          <a class="docs-nav-link" href="/">Overview</a>
          <a class="docs-nav-link" href="/#why">Why barecn</a>
          <a class="docs-nav-link" href="/#install">Quick Install</a>
          <a class="docs-nav-link" href="/r/registry.json" target="_blank" rel="noreferrer">
            <span class="flex-1 font-mono text-xs">/r/registry.json</span>
            <span class="text-[10px] text-muted-foreground">↗</span>
          </a>
        </nav>

        <div class="border-t border-border/70 pt-3 space-y-1">
          <div class="px-2 pb-1 text-[10px] font-mono font-semibold uppercase tracking-wider text-muted-foreground">Components</div>
          {{range .Groups}}
          <details class="docs-nav-group" open>
            <summary>
              <svg class="docs-nav-chev size-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="m9 18 6-6-6-6"/></svg>
              <span class="flex-1">{{.Name}}</span>
              <span class="font-mono text-[10px] font-normal">{{len .Components}}</span>
            </summary>
            <div class="space-y-0.5 pb-1">
              {{range .Components}}
              <a class="docs-nav-link docs-nav-sublink{{if eq .Slug $.Component.Slug}} docs-nav-active{{end}}" href="/c/{{.Slug}}"{{if eq .Slug $.Component.Slug}} aria-current="page"{{end}} data-search-text="{{.Name}} {{.Keywords}}">{{.ShortName}}</a>
              {{end}}
            </div>
          </details>
          {{end}}
          <div id="sidebar-no-results" hidden class="px-3 py-6 text-center text-xs text-muted-foreground">No matching components.</div>
        </div>

        <nav aria-label="For AI Agents" class="border-t border-border/70 pt-3 space-y-0.5">
          <div class="px-2 pb-1 text-[10px] font-mono font-semibold uppercase tracking-wider text-muted-foreground">For AI Agents</div>
          <a class="docs-nav-link" href="/llms.txt" target="_blank" rel="noreferrer">
            <span class="flex-1 font-mono text-xs">/llms.txt</span>
            <span class="text-[10px] text-muted-foreground">↗</span>
          </a>
          <a class="docs-nav-link" href="/llms-full.txt" target="_blank" rel="noreferrer">
            <span class="flex-1 font-mono text-xs">/llms-full.txt</span>
            <span class="text-[10px] text-muted-foreground">↗</span>
          </a>
        </nav>
      </div>

      <div class="border-t border-border/70 px-4 py-3 text-xs space-y-1.5">
        <div class="flex items-center justify-between gap-2">
          <a href="https://kitze.io" target="_blank" rel="noreferrer" class="font-medium text-foreground no-underline hover:underline">Made by @thekitze ↗</a>
          <a href="https://ui.kitze.io" target="_blank" rel="noreferrer" class="font-mono text-[10px] text-muted-foreground no-underline hover:text-foreground">React docs ↗</a>
        </div>
        <div class="font-mono text-[10px] text-muted-foreground">Pure HTML · Tailwind v4 · 0 React</div>
      </div>
    </aside>

    <!-- Main Column -->
    <div class="flex min-w-0 flex-1 flex-col">
      <header id="top-header" class="docs-topbar sticky top-0 z-30 flex h-16 shrink-0 items-center justify-between gap-3 px-4 sm:px-8" data-bare-scrolling-header data-threshold="24">
        <div class="flex min-w-0 items-center gap-2 text-sm">
          <button type="button" class="btn md:hidden shrink-0" data-variant="outline" data-size="icon-sm" data-bare-open="mobile-nav-drawer" aria-label="Open navigation menu">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="18" y2="18"/></svg>
          </button>
          <a href="/" class="flex md:hidden items-center gap-2 no-underline text-foreground font-bold tracking-tight shrink-0">
            <img src="/logo-64.png" alt="barecn logo" width="28" height="28" class="size-7 rounded-md" />
            <span class="text-sm">barecn</span>
          </a>
          <a href="/" class="hidden md:inline text-muted-foreground no-underline hover:text-foreground">barecn</a>
          <span class="hidden md:inline text-muted-foreground" aria-hidden="true">›</span>
          <span class="hidden lg:inline text-muted-foreground">{{.Component.Category}}</span>
          <span class="hidden lg:inline text-muted-foreground" aria-hidden="true">›</span>
          <span class="hidden sm:inline truncate font-medium">{{.Component.Name}}</span>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <button type="button" id="topbar-copy-agents" class="btn docs-copy-btn" data-variant="outline" data-size="sm" data-copy-full-agent>
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>
            <span class="hidden sm:inline" data-copy-label>Copy for Agents</span>
            <span class="sm:hidden" data-copy-label-short>Agents</span>
          </button>

          <button type="button" id="mobile-mode-toggle" class="btn mobile-mode-pill hidden md:inline-flex" data-variant="outline" data-size="sm" data-bare-mobile-toggle aria-pressed="false">
            <span id="mobile-mode-icon" aria-hidden="true">🖥</span>
            <span id="mobile-mode-label">Desktop</span>
          </button>

          <button type="button" class="btn hidden sm:inline-flex" data-variant="outline" data-size="sm" data-bare-open="spotlight" aria-label="Search components">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
            <kbd class="kbd text-[10px]">⌘K</kbd>
          </button>

          <a href="https://github.com/kitze/barecn" target="_blank" rel="noreferrer" class="btn" data-variant="outline" data-size="sm" aria-label="GitHub repository" title="GitHub: kitze/barecn">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12"/></svg>
            <span class="hidden lg:inline">GitHub</span>
          </a>

          <button type="button" data-bare-theme-switch data-variant="slider"></button>
        </div>
      </header>

      <main class="mx-auto w-full max-w-4xl space-y-8 px-4 py-8 sm:px-8 sm:py-10">
        <!-- Header -->
        <section class="space-y-4">
          <div class="flex flex-wrap items-center gap-2">
            <span class="bare-badge" data-color="emerald" data-size="xs">{{.Component.Category}}</span>
            {{if .Component.Responsive}}<span class="bare-badge" data-color="violet" data-size="xs">Desktop ↔ Mobile Sheet</span>{{end}}
            <a href="/r/{{.Component.Slug}}.json" target="_blank" rel="noreferrer" class="badge font-mono text-[11px] no-underline hover:underline" data-variant="outline">/r/{{.Component.Slug}}.json ↗</a>
          </div>
          <h1 class="text-3xl font-bold tracking-tight sm:text-4xl">{{.Component.Name}}</h1>
          <p class="max-w-2xl text-base leading-relaxed text-muted-foreground">{{.Component.Description}}</p>
        </section>

        <!-- shadcn CLI Install Bar -->
        <section class="rounded-xl border border-border bg-card p-4 space-y-3" aria-label="Install with shadcn CLI">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="code-tab-group" role="group" aria-label="Package runner">
              <button type="button" class="code-tab-btn" aria-pressed="true" data-pm="npx">npx</button>
              <button type="button" class="code-tab-btn" aria-pressed="false" data-pm="pnpm">pnpm</button>
              <button type="button" class="code-tab-btn" aria-pressed="false" data-pm="bunx">bunx</button>
            </div>
            <button type="button" id="btn-copy-cli" class="btn docs-copy-btn" data-variant="outline" data-size="xs">
              <span data-copy-label>Copy Command</span>
            </button>
          </div>
          <div class="code-panel">
            <pre><code id="cli-install-cmd">npx shadcn@latest add https://barecn.kitze.io/r/{{.Component.Slug}}.json</code></pre>
          </div>
        </section>

        <!-- Live Interactive Preview -->
        <section class="card docs-card" aria-label="Live Interactive Preview">
          <div class="flex items-center justify-between gap-2 border-b border-border px-4 py-2.5 text-[11px] font-mono text-muted-foreground">
            <span class="flex items-center gap-2">
              <span class="size-1.5 rounded-full bg-lime-600 dark:bg-lime-400"></span>
              LIVE INTERACTIVE PREVIEW
            </span>
            {{if .Component.Responsive}}
            <button type="button" class="btn hidden md:inline-flex" data-variant="ghost" data-size="xs" data-bare-mobile-toggle>
              Toggle Sheet Mode
            </button>
            {{end}}
          </div>
          <div class="docs-preview-grid min-h-40 flex items-center">
            {{.PreviewHTML}}
          </div>
          <div class="docs-card-foot">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-2">
                <button type="button" id="btn-copy-html" class="btn docs-copy-btn" data-variant="outline" data-size="xs">
                  <span data-copy-label>{{if eq .Component.SnippetLanguage "js"}}Copy JS{{else}}Copy HTML{{end}}</span>
                </button>
                <button type="button" id="btn-copy-bot" class="btn docs-copy-btn" data-variant="outline" data-size="xs">
                  <span data-copy-label>Copy for Bot</span>
                </button>
              </div>
              {{if .Component.SnippetTag}}
              <div class="code-tab-group" role="group" aria-label="Snippet syntax">
                <button type="button" id="tab-attr" class="code-tab-btn" aria-pressed="true">data-bare-*</button>
                <button type="button" id="tab-tag" class="code-tab-btn" aria-pressed="false">&lt;bare-*&gt;</button>
              </div>
              {{end}}
            </div>
            <div class="code-panel">
              <pre><code id="comp-code-block">{{.Component.SnippetAttr}}</code></pre>
            </div>
          </div>
        </section>

        <!-- Attributes & JS API Reference -->
        <section class="space-y-3" aria-label="Attributes and JS API Reference">
          <h2 class="text-xl font-bold tracking-tight">Attributes &amp; API</h2>
          <div class="overflow-x-auto rounded-xl border border-border bg-card">
            <table class="w-full text-left text-sm">
              <thead class="border-b border-border bg-muted/50 text-xs font-mono uppercase tracking-wider text-muted-foreground">
                <tr>
                  <th class="px-4 py-2.5">Attribute / API</th>
                  <th class="px-4 py-2.5">Values</th>
                  <th class="px-4 py-2.5">Description</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border/70">
                {{range .Component.APIRows}}
                <tr>
                  <td class="px-4 py-2.5 font-mono text-xs font-medium text-foreground whitespace-nowrap">{{.Name}}</td>
                  <td class="px-4 py-2.5 font-mono text-xs text-muted-foreground whitespace-nowrap">{{.Values}}</td>
                  <td class="px-4 py-2.5 text-xs text-muted-foreground leading-relaxed">{{.Description}}</td>
                </tr>
                {{end}}
              </tbody>
            </table>
          </div>
        </section>

        <!-- Kitze Sponsors -->
        {{.SponsorsHTML}}

        <!-- Previous / Next Navigation -->
        <nav class="grid gap-3 pt-4 sm:grid-cols-2 border-t border-border" aria-label="Component pagination">
          {{if .Prev}}
          <a href="/c/{{.Prev.Slug}}" class="rounded-xl border border-border bg-card p-4 no-underline text-foreground hover:border-ring transition-colors">
            <div class="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">← Previous</div>
            <div class="mt-1 text-sm font-semibold">{{.Prev.Name}}</div>
          </a>
          {{else}}
          <a href="/" class="rounded-xl border border-border bg-card p-4 no-underline text-foreground hover:border-ring transition-colors">
            <div class="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">← Back</div>
            <div class="mt-1 text-sm font-semibold">All Components Overview</div>
          </a>
          {{end}}

          {{if .Next}}
          <a href="/c/{{.Next.Slug}}" class="rounded-xl border border-border bg-card p-4 text-right no-underline text-foreground hover:border-ring transition-colors">
            <div class="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">Next →</div>
            <div class="mt-1 text-sm font-semibold">{{.Next.Name}}</div>
          </a>
          {{else}}
          <a href="/" class="rounded-xl border border-border bg-card p-4 text-right no-underline text-foreground hover:border-ring transition-colors">
            <div class="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">Home →</div>
            <div class="mt-1 text-sm font-semibold">Overview &amp; Playground</div>
          </a>
          {{end}}
        </nav>
      </main>
    </div>
  </div>

  <!-- Mobile Navigation Sheet -->
  <dialog id="mobile-nav-drawer" data-bare-responsive-drawer data-force-mobile="true" data-size="md">
    <div class="bare-drawer-panel">
      <div class="bare-drawer-handle-bar"><div class="bare-drawer-handle"></div></div>
      <header class="bare-drawer-header">
        <div class="flex items-center gap-2.5">
          <img src="/logo-64.png" alt="barecn logo" width="28" height="28" class="size-7 rounded-md" />
          <div>
            <h2 class="bare-drawer-title">barecn</h2>
            <p class="bare-drawer-desc">Zero-React UI Primitives</p>
          </div>
        </div>
        <button type="button" class="bare-drawer-close" data-bare-close aria-label="Close navigation">✕</button>
      </header>
      <div class="bare-drawer-body space-y-3" id="mobile-nav-tree"></div>
    </div>
  </dialog>

  <!-- Global Command Palette (⌘K) -->
  <dialog id="spotlight" data-bare-command data-shortcut>
    <div class="bare-command-box">
      <div class="bare-command-input-wrap">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="text-muted-foreground shrink-0"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
        <input class="bare-command-input" type="search" placeholder="Jump to any component or action..." aria-label="Search commands" />
      </div>
      <div class="bare-command-list">
        <div class="bare-command-group">
          <div class="bare-command-group-label">Actions</div>
          <button type="button" class="bare-command-item" data-keywords="theme dark light mode" onclick="barecn.toggleTheme()"><span>Toggle Dark / Light Theme</span><kbd class="kbd">Theme</kbd></button>
          <button type="button" class="bare-command-item" data-keywords="mobile sheet desktop responsive" onclick="barecn.toggleForceMobile()"><span>Toggle Mobile Sheet Mode</span><kbd class="kbd">Sheet</kbd></button>
          <a href="/" class="bare-command-item" data-keywords="home overview playground"><span>All Components Overview</span><span class="font-mono text-[10px] text-muted-foreground">/</span></a>
        </div>
        <div class="bare-command-group">
          <div class="bare-command-group-label">Components</div>
          {{range .Groups}}{{range .Components}}
          <a href="/c/{{.Slug}}" class="bare-command-item" data-keywords="{{.Keywords}}"><span>{{.Name}}</span><span class="font-mono text-[10px] text-muted-foreground">/c/{{.Slug}}</span></a>
          {{end}}{{end}}
        </div>
        <div data-command-empty hidden class="py-8 text-center text-xs text-muted-foreground">No matching components.</div>
      </div>
    </div>
  </dialog>

  <script type="module" src="/dist/barecn.min.js?v={{.JSHash}}"></script>
  <script>
    (function () {
      var SLUG = "{{.Component.Slug}}";
      var SNIPPET_LANG = "{{.Component.SnippetLanguage}}";
      var SNIPPET_DATA = {{.SnippetJSON}};
      var BOT_SPEC = {{.BotSpecJSON}};

      function copyText(text) {
        if (navigator.clipboard && navigator.clipboard.writeText) {
          return navigator.clipboard.writeText(text).catch(function () { return fallbackCopy(text); });
        }
        return fallbackCopy(text);
      }
      function fallbackCopy(text) {
        return new Promise(function (resolve, reject) {
          var ta = document.createElement("textarea");
          ta.value = text;
          ta.style.position = "fixed";
          ta.style.opacity = "0";
          document.body.appendChild(ta);
          try {
            ta.select();
            var ok = document.execCommand("copy");
            if (!ok) throw new Error("Copy failed");
            resolve();
          } catch (err) {
            reject(err);
          } finally {
            ta.remove();
          }
        });
      }
      function flashBtn(btn, label) {
        if (!btn) return;
        var span = btn.querySelector("[data-copy-label]") || btn;
        var orig = span.dataset.origLabel || span.textContent;
        span.dataset.origLabel = orig;
        span.textContent = label || "Copied";
        btn.dataset.copied = "true";
        clearTimeout(btn._t);
        btn._t = setTimeout(function () { span.textContent = orig; delete btn.dataset.copied; }, 1600);
      }

      // Package runner CLI tabs
      var cliEl = document.getElementById("cli-install-cmd");
      var url = "https://barecn.kitze.io/r/" + SLUG + ".json";
      var cmds = {
        npx: "npx shadcn@latest add " + url,
        pnpm: "pnpm dlx shadcn@latest add " + url,
        bunx: "bunx --bun shadcn@latest add " + url
      };
      document.querySelectorAll("[data-pm]").forEach(function (btn) {
        btn.addEventListener("click", function () {
          document.querySelectorAll("[data-pm]").forEach(function (b) { b.setAttribute("aria-pressed", String(b === btn)); });
          if (cliEl) cliEl.textContent = cmds[btn.dataset.pm] || cmds.npx;
        });
      });
      document.getElementById("btn-copy-cli")?.addEventListener("click", function () {
        var btn = this;
        copyText(cliEl ? cliEl.textContent : cmds.npx).then(function () {
          flashBtn(btn, "Copied");
          window.barecn?.toast({ title: "Copied shadcn CLI command", category: "success" });
        }).catch(function () {
          window.barecn?.toast({ title: "Could not copy command", category: "error" });
        });
      });

      // Code tabs & copy buttons
      var activeCode = SNIPPET_DATA.attr;
      var codeBlock = document.getElementById("comp-code-block");
      var tabAttr = document.getElementById("tab-attr");
      var tabTag = document.getElementById("tab-tag");
      tabAttr?.addEventListener("click", function () {
        activeCode = SNIPPET_DATA.attr;
        tabAttr.setAttribute("aria-pressed", "true");
        tabTag?.setAttribute("aria-pressed", "false");
        if (codeBlock) codeBlock.textContent = activeCode;
      });
      tabTag?.addEventListener("click", function () {
        activeCode = SNIPPET_DATA.tag;
        tabTag.setAttribute("aria-pressed", "true");
        tabAttr?.setAttribute("aria-pressed", "false");
        if (codeBlock) codeBlock.textContent = activeCode;
      });
      document.getElementById("btn-copy-html")?.addEventListener("click", function () {
        var btn = this;
        copyText(activeCode).then(function () {
          flashBtn(btn, "Copied");
          window.barecn?.toast({ title: SNIPPET_LANG === "js" ? "Copied JS snippet" : "Copied HTML snippet", category: "success" });
        }).catch(function () {
          window.barecn?.toast({ title: "Could not copy snippet", category: "error" });
        });
      });
      document.getElementById("btn-copy-bot")?.addEventListener("click", function () {
        var btn = this;
        copyText(BOT_SPEC).then(function () {
          flashBtn(btn, "Copied");
          window.barecn?.toast({ title: "Copied agent spec", category: "success" });
        }).catch(function () {
          window.barecn?.toast({ title: "Could not copy agent spec", category: "error" });
        });
      });

      // Full agent instructions copy
      document.querySelectorAll("[data-copy-full-agent]").forEach(function (btn) {
        btn.addEventListener("click", function () {
          fetch("/llms-full.txt").then(function (r) {
            if (!r.ok) throw new Error("Failed to fetch agent spec: " + r.status);
            return r.text();
          }).then(function (txt) {
            if (!txt.trim()) throw new Error("Empty agent specification");
            return copyText(txt);
          }).then(function () {
            flashBtn(btn, "Copied");
            window.barecn?.toast({ title: "Copied full agent spec", description: "Paste into Claude, Codex, Cursor, or Antigravity.", category: "success" });
          }).catch(function () {
            window.barecn?.toast({ title: "Could not copy full agent spec", category: "error" });
          });
        });
      });

      // Mirror desktop sidebar into mobile drawer & filter
      var desktopTree = document.getElementById("sidebar-nav-tree");
      var mobileTree = document.getElementById("mobile-nav-tree");
      if (desktopTree && mobileTree) {
        mobileTree.innerHTML = desktopTree.innerHTML;
        mobileTree.querySelectorAll("[id]").forEach(function (n) { n.removeAttribute("id"); });
      }
      var filterInput = document.getElementById("sidebar-filter");
      var filterClear = document.getElementById("sidebar-filter-clear");
      if (filterInput && desktopTree) {
        var apply = function () {
          var q = filterInput.value.trim().toLowerCase();
          if (filterClear) filterClear.hidden = !q;
          var total = 0;
          desktopTree.querySelectorAll("details.docs-nav-group").forEach(function (g) {
            var shown = 0;
            g.querySelectorAll("a.docs-nav-sublink").forEach(function (a) {
              var hay = (a.textContent + " " + (a.dataset.searchText || "")).toLowerCase();
              var m = !q || hay.indexOf(q) !== -1;
              a.hidden = !m;
              if (m) shown++;
            });
            g.hidden = shown === 0;
            if (q && shown > 0) g.open = true;
            total += shown;
          });
          var empty = desktopTree.querySelector("#sidebar-no-results");
          if (empty) empty.hidden = total > 0;
        };
        filterInput.addEventListener("input", apply);
        filterClear?.addEventListener("click", function () { filterInput.value = ""; apply(); filterInput.focus(); });
      }

      // Mobile mode readout
      function syncMobileReadout() {
        var forced = document.documentElement.dataset.bareForceMobile === "true";
        var icon = document.getElementById("mobile-mode-icon");
        var lbl = document.getElementById("mobile-mode-label");
        if (icon) icon.textContent = forced ? "📱" : "🖥";
        if (lbl) lbl.textContent = forced ? "Mobile Sheet" : "Desktop";
      }
      window.addEventListener("bare:mobile-mode-change", syncMobileReadout);
      syncMobileReadout();

      // Hydrate exact bundle size badge
      fetch("/dist/metrics.json?v={{.MetricsHash}}")
        .then(function (r) { return r.ok ? r.json() : null; })
        .then(function (rows) {
          if (!Array.isArray(rows)) return;
          var js = rows.find(function (r) { return r.file.indexOf("barecn.min.js") === 0; });
          var badge = document.getElementById("sidebar-bundle-badge");
          if (js && badge) badge.textContent = (js.gzipBytes / 1024).toFixed(2) + " KB gz";
        })
        .catch(function () {});

      // Component-specific interactive preview script
      {{.DemoScript}}
    })();
  </script>
</body>
</html>
`))

func handleComponentPage(cssHash, jsHash, metricsHash string, sponsors *sponsorsStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/c/")
		slug = strings.TrimSuffix(slug, "/")
		if slug == "" || strings.Contains(slug, "/") {
			http.NotFound(w, r)
			return
		}
		c, idx, ok := findComponent(slug)
		if !ok {
			http.NotFound(w, r)
			return
		}

		var prev, next *Component
		if idx > 0 {
			p := catalog[idx-1]
			prev = &p
		}
		if idx < len(catalog)-1 {
			n := catalog[idx+1]
			next = &n
		}

		snipBytes, _ := json.Marshal(map[string]string{
			"attr": c.SnippetAttr,
			"tag":  c.SnippetTag,
		})
		botBytes, _ := json.Marshal(c.BotSpec())

		var buf bytes.Buffer
		err := componentPageTmpl.Execute(&buf, componentPageData{
			Component:    c,
			Groups:       catalogGroups,
			Prev:         prev,
			Next:         next,
			CSSHash:      cssHash,
			JSHash:       jsHash,
			MetricsHash:  metricsHash,
			SnippetJSON:  template.JS(snipBytes),
			BotSpecJSON:  template.JS(botBytes),
			PreviewHTML:  template.HTML(c.PreviewHTML),
			DemoScript:   template.JS(c.DemoScript),
			SponsorsHTML: renderCompactSponsorsHTML(sponsors.List(r.Context())),
		})
		if err != nil {
			http.Error(w, "render component page", http.StatusInternalServerError)
			return
		}
		writeBytes(w, r, buf.Bytes(), "text/html; charset=utf-8", "public, max-age=60, must-revalidate")
	}
}
