# barecn

Zero-React UI primitives. Pure HTML, Tailwind v4, 12 KB. Built on native `<dialog>`, Popover API, and `data-bare-*` attributes (with `<bare-*>` Custom Element aliases and backwards-compatible `data-kitze-*` / `window.kitzeUI` aliases). Full `shadcn` CLI registry support.

- Live docs & playground: `https://barecn.kitze.io`
- GitHub repository: `https://github.com/kitze/barecn`
- Per-component pages: `https://barecn.kitze.io/c/{slug}`
- Dynamic OG images: `https://barecn.kitze.io/og/{slug}.png`
- shadcn Registry: `https://barecn.kitze.io/r/registry.json`
- Agent endpoints: `https://barecn.kitze.io/llms.txt` and `https://barecn.kitze.io/llms-full.txt`

## Install via shadcn CLI

```bash
npx shadcn@latest add https://barecn.kitze.io/r/responsive-dialog.json
```

## Primitives

| Primitive | First-Class Attribute | Custom Element Alias |
| --- | --- | --- |
| ResponsiveDialog | `<dialog data-bare-responsive-drawer>` (`data-force-mobile="true"` supported) | `<bare-responsive-drawer>` |
| Dropdown Menu | `<div data-bare-dropdown>` (2-step `data-confirm-inline` + `⌘/Ctrl+click` bypass) | `<bare-dropdown>` |
| Popover | `<div data-bare-popover>` (smart viewport flip + mobile sheet) | `<bare-popover>` |
| SegmentedControl | `<div data-bare-segmented-control>` (gliding CSS-var pill + roving tabindex) | `<bare-segmented-control>` |
| Tabs | `<div data-bare-tabs>` / `<div data-bare-tab-panels>` | `<bare-tabs>` |
| Command Palette | `<dialog data-bare-command data-shortcut>` (`⌘K` / `Ctrl+K`) | `<bare-command shortcut>` |
| Theme Switch | `<button data-bare-theme-switch data-variant="slider\|minimal">` | `<bare-theme-switch>` |
| Toasts | `window.barecn.toast({ title, description, category, action })` | `.toaster` / `.toast` |
| Auto-Init | `window.barecn.init(root)` + automatic `DOMContentLoaded` & `MutationObserver` | — |

## Build & Run

```bash
bun install
npm run build
CGO_ENABLED=0 go build -o server .
./server
```

Health check: `GET /api/health` -> `{"status":"ok"}`.
See `dist/metrics.json` for exact minified, gzipped, and brotli bundle sizes.
