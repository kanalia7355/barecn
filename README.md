# kitze-ui-basecoat

Zero-React `ui.kitze` component primitives built on **Tailwind CSS v4 + Basecoat CSS (`basecoat-css`) + Native `<dialog>` + Popover API + `data-kitze-*` attributes** (with optional `<kitze-*>` Custom Element aliases).

Live docs & playground: `https://basecoat.kitze.io`
Agent endpoints: `https://basecoat.kitze.io/llms.txt` and `https://basecoat.kitze.io/llms-full.txt`

## Primitives

| Primitive | First-Class Attribute | Custom Element Alias |
| --- | --- | --- |
| ResponsiveDrawer | `<dialog data-kitze-responsive-drawer>` (`data-force-mobile="true"` supported) | `<kitze-responsive-drawer>` |
| Dropdown Menu | `<div data-kitze-dropdown>` (2-step `data-confirm-inline` + `⌘/Ctrl+click` bypass) | `<kitze-dropdown>` |
| Popover | `<div data-kitze-popover>` (smart viewport flip) | `<kitze-popover>` |
| SegmentedControl | `<div data-kitze-segmented-control>` (gliding CSS-var pill + roving tabindex) | `<kitze-segmented-control>` |
| Tabs | `<div data-kitze-tabs>` (ARIA tablist + Arrow/Home/End nav) | `<kitze-tabs>` |
| Command Palette | `<dialog data-kitze-command data-shortcut>` (`⌘K` / `Ctrl+K`) | `<kitze-command shortcut>` |
| Theme Switch | `<button data-kitze-theme-switch data-variant="slider\|minimal">` | `<kitze-theme-switch>` |
| Toasts | `window.kitzeUI.toast({ title, description, category, action })` | Basecoat `.toaster` / `.toast` |
| Auto-Init | `window.kitzeUI.init(root)` + automatic `DOMContentLoaded` & `MutationObserver` | — |

## Build & Run

```bash
bun install
npm run build
CGO_ENABLED=0 go build -o server .
./server
```

Health check: `GET /api/health` -> `{"status":"ok"}`.
See `dist/metrics.json` for exact minified, gzipped, and brotli bundle sizes.
