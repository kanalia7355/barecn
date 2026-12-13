package main

import (
	"fmt"
	"strings"
)

type APIRow struct {
	Name        string
	Values      string
	Description string
}

type Component struct {
	Slug         string
	Name         string
	ShortName    string
	Category     string
	CategorySlug string
	Description  string
	Behavior     string
	Keywords     string
	Responsive   bool
	PreviewHTML  string
	DemoScript   string
	SnippetAttr  string
	SnippetTag   string
	APIRows      []APIRow
}

type CategoryGroup struct {
	Name       string
	Slug       string
	Components []Component
}

func (c Component) SnippetLanguage() string {
	if c.Slug == "ui-alert" || c.Slug == "toast" {
		return "js"
	}
	return "html"
}

func (c Component) RegistryHTML() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("<!-- barecn component: %s (%s) -->\n", c.Name, c.Slug))
	b.WriteString(fmt.Sprintf("<!-- Docs: https://barecn.kitze.io/c/%s -->\n", c.Slug))
	b.WriteString("<!-- Requires barecn/barecn.min.css and barecn/barecn.min.js loaded once per page -->\n\n")
	if c.SnippetLanguage() == "js" {
		b.WriteString("<script type=\"module\">\n")
		b.WriteString(c.SnippetAttr)
		b.WriteString("\n</script>\n")
	} else {
		b.WriteString(c.SnippetAttr)
		b.WriteString("\n")
	}
	return b.String()
}

func (c Component) BotSpec() string {
	lang := c.SnippetLanguage()
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# %s — barecn (Zero-React)\n", c.Name))
	b.WriteString(fmt.Sprintf("Docs: https://barecn.kitze.io/c/%s\n", c.Slug))
	b.WriteString(fmt.Sprintf("shadcn CLI: npx shadcn@latest add https://barecn.kitze.io/r/%s.json\n", c.Slug))
	b.WriteString("Full spec: https://barecn.kitze.io/llms-full.txt\n\n")
	b.WriteString("## Install (once per page)\n")
	b.WriteString(`<link rel="stylesheet" href="https://barecn.kitze.io/dist/barecn.min.css" />` + "\n")
	b.WriteString(`<script type="module" src="https://barecn.kitze.io/dist/barecn.min.js"></script>` + "\n\n")
	b.WriteString("## Behavior\n")
	b.WriteString(c.Behavior + "\n\n")
	b.WriteString("## Attributes & API\n")
	for _, row := range c.APIRows {
		b.WriteString(fmt.Sprintf("- `%s` (%s): %s\n", row.Name, row.Values, row.Description))
	}
	b.WriteString("\n## Copy-Paste Snippet\n```" + lang + "\n")
	b.WriteString(c.SnippetAttr)
	b.WriteString("\n```\n")
	if c.SnippetTag != "" {
		b.WriteString("\n## Optional Custom Element Alias\n```html\n")
		b.WriteString(c.SnippetTag)
		b.WriteString("\n```\n")
	}
	return b.String()
}

var catalog = []Component{
	// =========================================================================
	// RESPONSIVE (8)
	// =========================================================================
	{
		Slug:         "responsive-dialog",
		Name:         "ResponsiveDialog",
		ShortName:    "ResponsiveDialog",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Centered modal dialog on desktop, 1:1 pointer-tracked swipe-to-dismiss bottom sheet on mobile.",
		Behavior:     "Centered modal on desktop (>= 768px), 1:1 pointer-tracked swipe-to-dismiss bottom sheet on mobile (< 768px or barecn.setForceMobile(true)). Single native <dialog> markup.",
		Keywords:     "responsive dialog bottom drawer modal sheet swipe native dialog",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-2.5">
  <button type="button" class="btn" data-bare-open="c-demo-dialog">Open Responsive Dialog</button>
  <button type="button" class="btn" data-variant="outline" data-bare-open="c-demo-dialog" data-bare-force-mobile="true">Force Bottom Sheet</button>
  <button type="button" class="btn" data-variant="secondary" id="c-btn-imp-dialog">Imperative barecn.dialog()</button>
</div>
<dialog id="c-demo-dialog" data-bare-responsive-drawer data-size="md">
  <div class="bare-drawer-panel">
    <div class="bare-drawer-handle-bar"><div class="bare-drawer-handle"></div></div>
    <header class="bare-drawer-header">
      <div>
        <h2 class="bare-drawer-title">Workspace Settings</h2>
        <p class="bare-drawer-desc">Single native &lt;dialog&gt; adapts between centered modal and swipeable sheet.</p>
      </div>
      <button type="button" class="bare-drawer-close" data-bare-close aria-label="Close">✕</button>
    </header>
    <div class="bare-drawer-body space-y-3">
      <div class="space-y-1">
        <label class="label text-xs" for="c-dlg-name">Project Name</label>
        <input id="c-dlg-name" class="input" type="text" value="barecn-app" />
      </div>
      <label class="bare-labeled-control">
        <input type="checkbox" class="input" role="switch" checked />
        <span>Enable automatic mobile sheets</span>
      </label>
    </div>
    <footer class="bare-drawer-footer">
      <button type="button" class="btn" data-variant="outline" data-bare-close>Cancel</button>
      <button type="button" class="btn" data-bare-close onclick="barecn.toast({title:'Settings saved', category:'success'})">Save Changes</button>
    </footer>
  </div>
</dialog>`,
		DemoScript: `document.getElementById("c-btn-imp-dialog")?.addEventListener("click", function () {
  barecn.dialog({
    title: "Imperative Dialog",
    description: "Opened with barecn.dialog({...}) — zero static <dialog> markup needed.",
    html: '<p class="text-sm text-muted-foreground">Swipe down in Mobile Sheet Mode or press Escape to dismiss.</p>',
    footer: '<button type="button" class="btn" data-bare-close>Got it</button>',
    size: "sm"
  });
});`,
		SnippetAttr: `<button type="button" class="btn" data-bare-open="settings">Open Dialog</button>
<dialog id="settings" data-bare-responsive-drawer data-size="md">
  <div class="bare-drawer-panel">
    <div class="bare-drawer-handle-bar"><div class="bare-drawer-handle"></div></div>
    <header class="bare-drawer-header">
      <div>
        <h2 class="bare-drawer-title">Settings</h2>
        <p class="bare-drawer-desc">Centered on desktop, bottom sheet on mobile.</p>
      </div>
      <button type="button" class="bare-drawer-close" data-bare-close aria-label="Close">✕</button>
    </header>
    <div class="bare-drawer-body">
      <p class="text-sm text-muted-foreground">Dialog content goes here.</p>
    </div>
    <footer class="bare-drawer-footer">
      <button type="button" class="btn" data-variant="outline" data-bare-close>Cancel</button>
      <button type="button" class="btn" data-bare-close>Save</button>
    </footer>
  </div>
</dialog>`,
		SnippetTag: `<button type="button" class="btn" data-bare-open="settings">Open Dialog</button>
<bare-responsive-drawer id="settings" size="md">
  <dialog>
    <div class="bare-drawer-panel">
      <div class="bare-drawer-handle-bar"><div class="bare-drawer-handle"></div></div>
      <header class="bare-drawer-header">
        <div>
          <h2 class="bare-drawer-title">Settings</h2>
          <p class="bare-drawer-desc">Centered on desktop, bottom sheet on mobile.</p>
        </div>
        <button type="button" class="bare-drawer-close" data-bare-close aria-label="Close">✕</button>
      </header>
      <div class="bare-drawer-body">
        <p class="text-sm text-muted-foreground">Dialog content goes here.</p>
      </div>
      <footer class="bare-drawer-footer">
        <button type="button" class="btn" data-variant="outline" data-bare-close>Cancel</button>
        <button type="button" class="btn" data-bare-close>Save</button>
      </footer>
    </div>
  </dialog>
</bare-responsive-drawer>`,
		APIRows: []APIRow{
			{"data-bare-responsive-drawer", "boolean", "Activates responsive dialog / swipeable mobile bottom sheet behavior on <dialog>."},
			{"data-size", `"sm" | "md" | "lg"`, "Controls desktop modal max-width (26rem, 32rem, 44rem)."},
			{"data-force-mobile", `"true"`, "Forces bottom sheet presentation even on desktop viewports."},
			{"data-mobile-view", `"keep"`, "Keeps centered modal presentation even below 768px."},
			{"data-bare-open / data-bare-close", "element id / boolean", "Declarative open trigger and close buttons."},
			{"barecn.dialog(opts)", "JS API", "Imperatively opens a responsive dialog with title, description, html, footer, size."},
		},
	},
	{
		Slug:         "responsive-dropdown-menu",
		Name:         "ResponsiveDropdownMenu",
		ShortName:    "DropdownMenu",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Anchored Popover API dropdown menu on desktop, swipeable bottom sheet menu on mobile, with 2-step inline delete confirmation.",
		Behavior:     "Anchored Popover API menu on desktop; bottom drawer menu on mobile. Supports 2-step inline delete confirmation with Cmd/Ctrl+click bypass.",
		Keywords:     "responsive dropdown menu actions popover delete confirm inline",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-3">
  <div data-bare-dropdown data-title="Project Actions">
    <button type="button" class="btn" data-variant="outline" data-popover-trigger aria-haspopup="menu" aria-expanded="false">Project Actions ▾</button>
    <div popover="auto" role="menu">
      <div class="bare-menu-label">Actions</div>
      <button type="button" class="bare-menu-item" role="menuitem" onclick="barecn.toast({title:'Duplicated project', category:'info'})">Duplicate</button>
      <button type="button" class="bare-menu-item" role="menuitem" onclick="barecn.toast({title:'Link copied', category:'success'})">Copy Share Link</button>
      <div class="bare-menu-separator"></div>
      <button type="button" class="bare-menu-item" role="menuitem" data-variant="destructive" data-confirm-inline data-confirm-label="Sure? Click again">Delete Project</button>
    </div>
  </div>
  <span class="text-xs text-muted-foreground" id="c-dd-status">Click Delete twice (or ⌘/Ctrl+click to bypass)</span>
</div>`,
		DemoScript: `document.addEventListener("bare:confirmed-delete", function (e) {
  var el = document.getElementById("c-dd-status");
  if (el) el.textContent = e.detail && e.detail.bypassed ? "Bypassed with ⌘/Ctrl+click" : "Confirmed in 2 steps";
  barecn.toast({ title: "Project deleted", description: e.detail && e.detail.bypassed ? "Instant bypass." : "2-step inline confirm completed.", category: "error" });
});`,
		SnippetAttr: `<div data-bare-dropdown data-title="Actions">
  <button type="button" class="btn" data-variant="outline" data-popover-trigger aria-haspopup="menu">Actions ▾</button>
  <div popover="auto" role="menu">
    <button type="button" class="bare-menu-item" role="menuitem">Duplicate</button>
    <div class="bare-menu-separator"></div>
    <button type="button" class="bare-menu-item" role="menuitem" data-variant="destructive" data-confirm-inline data-confirm-label="Sure? Click again">Delete</button>
  </div>
</div>`,
		SnippetTag: `<bare-dropdown data-title="Actions">
  <button type="button" class="btn" data-variant="outline" data-popover-trigger aria-haspopup="menu">Actions ▾</button>
  <div popover="auto" role="menu">
    <button type="button" class="bare-menu-item" role="menuitem">Duplicate</button>
    <div class="bare-menu-separator"></div>
    <button type="button" class="bare-menu-item" role="menuitem" data-variant="destructive" data-confirm-inline data-confirm-label="Sure? Click again">Delete</button>
  </div>
</bare-dropdown>`,
		APIRows: []APIRow{
			{"data-bare-dropdown", "boolean", "Turns wrapper into a responsive dropdown menu."},
			{"data-popover-trigger", "boolean", "Marks the button that toggles the dropdown."},
			{"data-align", `"start" | "center" | "end"`, "Horizontal alignment relative to trigger."},
			{"data-confirm-inline", "boolean", "Requires a second click to confirm destructive menu item (⌘/Ctrl+click bypasses)."},
			{"bare:confirmed-delete", "CustomEvent", "Dispatched with { bypassed, item } when inline confirm completes."},
		},
	},
	{
		Slug:         "responsive-context-menu",
		Name:         "ResponsiveContextMenu",
		ShortName:    "ContextMenu",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Right-click context menu on desktop, 450ms long-press or action button bottom sheet on mobile.",
		Behavior:     "Right-click context menu on desktop; 450ms long-press on [data-context-trigger] or clicking [data-context-open] opens a bottom drawer on mobile.",
		Keywords:     "responsive context menu right click long press mobile sheet",
		Responsive:   true,
		PreviewHTML: `<div data-bare-context-menu data-title="Asset Actions" class="w-full max-w-md">
  <div data-context-trigger class="flex items-center justify-between gap-3 rounded-lg border border-dashed border-border bg-card p-5 text-sm">
    <div>
      <div class="font-medium">design-tokens.css</div>
      <div class="text-xs text-muted-foreground">Right-click here (desktop) or press &amp; hold 450ms (mobile)</div>
    </div>
    <button type="button" class="btn" data-variant="ghost" data-size="icon-sm" data-context-open aria-label="Open menu">⋮</button>
  </div>
  <div popover="auto" role="menu">
    <button type="button" class="bare-menu-item" role="menuitem" onclick="barecn.toast({title:'Renamed file', category:'info'})">Rename</button>
    <button type="button" class="bare-menu-item" role="menuitem" onclick="barecn.toast({title:'Copied path', category:'success'})">Copy Path</button>
    <div class="bare-menu-separator"></div>
    <button type="button" class="bare-menu-item" role="menuitem" data-variant="destructive" data-confirm-inline data-confirm-label="Sure? Click again">Move to Trash</button>
  </div>
</div>`,
		SnippetAttr: `<div data-bare-context-menu data-title="File Actions">
  <div data-context-trigger class="rounded-lg border border-dashed p-4">
    Right-click or hold 450ms
    <button type="button" data-context-open aria-label="Open menu">⋮</button>
  </div>
  <div popover="auto" role="menu">
    <button type="button" class="bare-menu-item" role="menuitem">Rename</button>
    <button type="button" class="bare-menu-item" role="menuitem" data-variant="destructive" data-confirm-inline>Delete</button>
  </div>
</div>`,
		APIRows: []APIRow{
			{"data-bare-context-menu", "boolean", "Enables desktop right-click + mobile long-press context menu."},
			{"data-context-trigger", "boolean", "Target region listening for contextmenu & 450ms touch hold."},
			{"data-context-open", "boolean", "Explicit button fallback to open the menu at the button or as a mobile sheet."},
			{"data-title", "string", "Title displayed in the mobile bottom sheet header."},
		},
	},
	{
		Slug:         "responsive-select",
		Name:         "ResponsiveSelect",
		ShortName:    "ResponsiveSelect",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Searchable keyboard-navigable listbox popover on desktop, bottom sheet picker on mobile, with native hidden form input.",
		Behavior:     "Searchable keyboard-navigable listbox popover on desktop; bottom sheet picker on mobile. Automatically maintains a hidden <input> for native form submission.",
		Keywords:     "responsive simple select listbox searchable dropdown form",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-3">
  <div id="c-demo-select" data-bare-select data-name="stack" data-value="barecn" data-searchable="true" data-title="Choose Stack" data-placeholder="Select stack...">
    <button type="button" class="bare-select-trigger" data-select-trigger></button>
    <div popover="auto" role="listbox">
      <button type="button" role="option" data-value="barecn">barecn + Tailwind v4</button>
      <button type="button" role="option" data-value="htmx">HTMX + Go Templates</button>
      <button type="button" role="option" data-value="rails">Rails + Hotwire</button>
      <button type="button" role="option" data-value="astro">Astro Islands</button>
      <button type="button" role="option" data-value="php">Laravel Blade</button>
    </div>
  </div>
  <span class="font-mono text-xs text-muted-foreground">Value: <strong id="c-select-out" class="text-foreground">barecn</strong></span>
</div>`,
		DemoScript: `document.getElementById("c-demo-select")?.addEventListener("bare:change", function (e) {
  var out = document.getElementById("c-select-out");
  if (out) out.textContent = e.detail.value;
});`,
		SnippetAttr: `<div data-bare-select data-name="stack" data-value="barecn" data-searchable="true" data-title="Choose Stack">
  <button type="button" class="bare-select-trigger" data-select-trigger></button>
  <div popover="auto" role="listbox">
    <button type="button" role="option" data-value="barecn">barecn + Tailwind v4</button>
    <button type="button" role="option" data-value="htmx">HTMX + Go</button>
    <button type="button" role="option" data-value="astro">Astro</button>
  </div>
</div>`,
		APIRows: []APIRow{
			{"data-bare-select", "boolean", "Turns wrapper into a responsive single-select listbox."},
			{"data-name", "string", "Auto-creates and syncs a hidden <input name=\"...\"> for native forms."},
			{"data-value", "string", "Initial and live selected option value."},
			{"data-searchable", `"true"`, "Prepends a live filter input inside the popover/sheet."},
			{"bare:change", "CustomEvent", "Emits { value, label } whenever selection changes."},
		},
	},
	{
		Slug:         "advanced-select",
		Name:         "AdvancedSelect",
		ShortName:    "AdvancedSelect",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Multi-select combobox with removable chips, live search, Select All / Clear controls, hidden form inputs, and mobile sheet.",
		Behavior:     "Multi-select popover with live search, removable chips up to data-max-badges, Select All / Clear controls, hidden form inputs, and mobile sheet presentation.",
		Keywords:     "advanced multi select combobox chips tags badges search",
		Responsive:   true,
		PreviewHTML: `<div class="space-y-2.5 w-full max-w-md">
  <div id="c-demo-multi" data-bare-multi-select data-name="features" data-value="dialog,popover" data-max-badges="3" data-title="Select Features" data-placeholder="Select primitives...">
    <button type="button" class="bare-select-trigger w-full" data-select-trigger></button>
    <div popover="auto" role="listbox" aria-multiselectable="true">
      <button type="button" role="option" data-value="dialog">Native &lt;dialog&gt;</button>
      <button type="button" role="option" data-value="popover">Popover API</button>
      <button type="button" role="option" data-value="sheets">Mobile Sheets</button>
      <button type="button" role="option" data-value="tailwind">Tailwind v4</button>
      <button type="button" role="option" data-value="registry">shadcn Registry</button>
    </div>
  </div>
  <div class="font-mono text-xs text-muted-foreground">Selected: <strong id="c-multi-out" class="text-foreground">dialog, popover</strong></div>
</div>`,
		DemoScript: `document.getElementById("c-demo-multi")?.addEventListener("bare:change", function (e) {
  var out = document.getElementById("c-multi-out");
  if (out) out.textContent = e.detail.values.length ? e.detail.values.join(", ") : "(none)";
});`,
		SnippetAttr: `<div data-bare-multi-select data-name="tags" data-value="dialog,popover" data-max-badges="3" data-title="Select Tags">
  <button type="button" class="bare-select-trigger" data-select-trigger></button>
  <div popover="auto" role="listbox" aria-multiselectable="true">
    <button type="button" role="option" data-value="dialog">Dialog</button>
    <button type="button" role="option" data-value="popover">Popover API</button>
    <button type="button" role="option" data-value="sheets">Mobile Sheets</button>
  </div>
</div>`,
		APIRows: []APIRow{
			{"data-bare-multi-select", "boolean", "Enables multi-select combobox with removable chips and mobile sheet."},
			{"data-value", "csv string", "Comma-separated initial selected values."},
			{"data-max-badges", "number", "Max chips rendered before summarizing as +N more (default 3)."},
			{"data-name", "string", "Syncs one hidden <input> per selected value for native form submits."},
			{"bare:change", "CustomEvent", "Emits { values: string[], labels: string[] }."},
		},
	},
	{
		Slug:         "picker-popover",
		Name:         "PickerPopover",
		ShortName:    "PickerPopover",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Viewport-flipping Popover API surface on desktop that automatically converts into a swipeable mobile bottom sheet.",
		Behavior:     "Viewport-flipping Popover API surface on desktop; automatically turns into a swipe bottom sheet on mobile when data-responsive=\"true\" or data-bare-picker-popover is set.",
		Keywords:     "picker responsive simple popover floating surface sheet",
		Responsive:   true,
		PreviewHTML: `<div data-bare-popover data-responsive="true" data-title="Webhook Endpoint">
  <button type="button" class="btn" data-variant="outline" data-popover-trigger aria-expanded="false">Configure Webhook</button>
  <div popover="auto" class="w-72 p-4 space-y-3">
    <div class="space-y-1">
      <div class="text-sm font-semibold">Deploy Webhook</div>
      <p class="text-xs text-muted-foreground">Receive JSON payloads on every release.</p>
    </div>
    <input class="input" type="url" value="https://api.example.com/hooks/deploy" />
    <div class="flex justify-end gap-2">
      <button type="button" class="btn" data-variant="outline" data-size="sm" data-bare-close>Cancel</button>
      <button type="button" class="btn" data-size="sm" data-bare-close onclick="barecn.toast({title:'Webhook saved', category:'success'})">Save</button>
    </div>
  </div>
</div>`,
		SnippetAttr: `<div data-bare-popover data-responsive="true" data-title="Webhook">
  <button type="button" class="btn" data-variant="outline" data-popover-trigger>Edit Webhook</button>
  <div popover="auto" class="w-72 p-4 space-y-3">
    <input class="input" type="url" placeholder="https://..." />
    <button type="button" class="btn" data-size="sm" data-bare-close>Save</button>
  </div>
</div>`,
		SnippetTag: `<bare-popover data-responsive="true" data-title="Webhook">
  <button type="button" class="btn" data-variant="outline" data-popover-trigger>Edit Webhook</button>
  <div popover="auto" class="w-72 p-4 space-y-3">
    <input class="input" type="url" placeholder="https://..." aria-label="Webhook URL" />
    <button type="button" class="btn" data-size="sm" data-bare-close>Save</button>
  </div>
</bare-popover>`,
		APIRows: []APIRow{
			{"data-bare-popover / data-bare-picker-popover", "boolean", "Activates viewport-flipping Popover API container."},
			{"data-responsive", `"true" | "false"`, "Switches to a mobile bottom sheet below 768px (default true on picker-popover)."},
			{"data-align", `"start" | "center" | "end"`, "Horizontal alignment against the trigger."},
			{"barecn.closeClosest(el)", "JS API", "Closes whichever popover or dialog encloses the element."},
		},
	},
	{
		Slug:         "simple-tooltip",
		Name:         "SimpleTooltip & HelpInfoCircle",
		ShortName:    "SimpleTooltip",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Hover/focus top-layer tooltip on desktop that adapts to a tap bottom sheet or inline popover on touch devices.",
		Behavior:     "Hover/focus top-layer tooltip on desktop; tap opens bottom sheet (data-mobile-view=\"bottom-drawer\") or inline popover (data-mobile-view=\"popover\") on mobile.",
		Keywords:     "simple conditional tooltip help info circle popover mobile",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-3">
  <button type="button" class="btn" data-variant="outline" data-bare-tooltip="Automatically turns into a bottom drawer on mobile." data-mobile-view="bottom-drawer" data-title="Responsive Tooltip">Hover or Tap Me</button>
  <span class="inline-flex items-center gap-1.5 text-sm">
    <span>API Rate Limit</span>
    <button type="button" class="bare-help-circle" data-bare-tooltip="Up to 1,000 requests per minute per workspace token." data-mobile-view="bottom-drawer" data-title="API Rate Limit" aria-label="Rate limit info">?</button>
  </span>
  <button type="button" class="btn" data-variant="secondary" data-size="sm" data-bare-tooltip="Inline mobile popover mode." data-mobile-view="popover">Inline Popover</button>
</div>`,
		SnippetAttr: `<button type="button" class="btn" data-variant="outline" data-bare-tooltip="Helpful detail" data-mobile-view="bottom-drawer" data-title="More Info">Hover / Tap</button>
<button type="button" class="bare-help-circle" data-bare-tooltip="Field help text" data-mobile-view="bottom-drawer" aria-label="Help">?</button>`,
		APIRows: []APIRow{
			{"data-bare-tooltip", "string", "Tooltip message rendered in a top-layer popover."},
			{"data-side", `"top" | "bottom"`, "Preferred vertical placement (flips if clipped)."},
			{"data-mobile-view", `"bottom-drawer" | "popover" | "keep"`, "Touch tap behavior on mobile viewports."},
			{"data-tooltip-disabled", `"true" | "false"`, "Conditionally suppresses tooltip display."},
			{".bare-help-circle", "CSS class", "Circular ? help icon button pairing cleanly with labels."},
		},
	},
	{
		Slug:         "responsive-segmented-control",
		Name:         "ResponsiveSegmentedControl",
		ShortName:    "SegmentedControl",
		Category:     "Responsive",
		CategorySlug: "responsive",
		Description:  "Gliding CSS-variable pill segmented control with roving tabindex on desktop, collapsing into a mobile bottom-sheet picker.",
		Behavior:     "Gliding CSS-variable pill indicator with Arrow/Home/End roving tabindex on desktop; collapses to a mobile bottom-drawer option picker when data-mobile-select=\"true\".",
		Keywords:     "responsive segmented control tabs pill toggle switch",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-4">
  <div id="c-demo-seg" data-bare-segmented-control data-mobile-select="true" data-title="Billing Cycle">
    <button type="button" role="tab" aria-selected="true" data-value="monthly">Monthly</button>
    <button type="button" role="tab" aria-selected="false" data-value="quarterly">Quarterly</button>
    <button type="button" role="tab" aria-selected="false" data-value="yearly">Yearly</button>
  </div>
  <span class="font-mono text-xs text-muted-foreground">Active: <strong id="c-seg-out" class="text-foreground">monthly</strong></span>
</div>`,
		DemoScript: `document.getElementById("c-demo-seg")?.addEventListener("bare:change", function (e) {
  var out = document.getElementById("c-seg-out");
  if (out) out.textContent = e.detail.value;
});`,
		SnippetAttr: `<div data-bare-segmented-control data-mobile-select="true" data-title="Billing">
  <button type="button" role="tab" aria-selected="true" data-value="monthly">Monthly</button>
  <button type="button" role="tab" aria-selected="false" data-value="yearly">Yearly</button>
</div>`,
		SnippetTag: `<bare-segmented-control data-mobile-select="true" data-title="Billing">
  <button type="button" role="tab" aria-selected="true" data-value="monthly">Monthly</button>
  <button type="button" role="tab" aria-selected="false" data-value="yearly">Yearly</button>
</bare-segmented-control>`,
		APIRows: []APIRow{
			{"data-bare-segmented-control", "boolean", "Enables gliding pill indicator and keyboard navigation."},
			{"data-mobile-select", `"true"`, "Collapses into a single trigger + mobile sheet picker below 768px."},
			{"data-title", "string", "Header title inside the mobile option sheet."},
			{"bare:change", "CustomEvent", "Emits { value } when active segment changes."},
		},
	},

	// =========================================================================
	// OVERLAYS & FEEDBACK (3)
	// =========================================================================
	{
		Slug:         "ui-alert",
		Name:         "UIAlert",
		ShortName:    "UIAlert",
		Category:     "Overlays & Feedback",
		CategorySlug: "overlays",
		Description:  "Promise-returning alert, confirm, and typed-phrase confirmDelete dialogs that adapt automatically to mobile sheets.",
		Behavior:     "Imperative Promise-returning alert, confirmation, and destructive delete dialogs (with optional exact-phrase confirmationText guard) that adapt automatically to mobile sheets.",
		Keywords:     "ui alert confirm delete modal promise dialog",
		Responsive:   true,
		PreviewHTML: `<div class="space-y-3">
  <div class="flex flex-wrap gap-2">
    <button type="button" class="btn" data-variant="outline" data-size="sm" id="c-btn-alert">Alert</button>
    <button type="button" class="btn" data-variant="secondary" data-size="sm" id="c-btn-confirm">Confirm</button>
    <button type="button" class="btn" data-variant="destructive" data-size="sm" id="c-btn-del">Confirm Delete</button>
    <button type="button" class="btn" data-variant="destructive" data-size="sm" id="c-btn-del-typed">Typed Confirm ("DELETE")</button>
  </div>
  <div class="font-mono text-xs text-muted-foreground" id="c-alert-out">Result: waiting...</div>
</div>`,
		DemoScript: `(function(){
  var out = document.getElementById("c-alert-out");
  document.getElementById("c-btn-alert")?.addEventListener("click", async function(){
    await barecn.alert({ title: "Deploy Complete", description: "barecn v1.0 is live." });
    if (out) out.textContent = "Result: acknowledged";
  });
  document.getElementById("c-btn-confirm")?.addEventListener("click", async function(){
    var ok = await barecn.confirm({ title: "Publish release?", description: "All subscribers will be notified.", confirmLabel: "Publish" });
    if (out) out.textContent = "Result: " + (ok ? "confirmed" : "cancelled");
  });
  document.getElementById("c-btn-del")?.addEventListener("click", async function(){
    var ok = await barecn.confirmDelete({ itemName: "staging-cluster" });
    if (out) out.textContent = "Result: " + (ok ? "deleted" : "cancelled");
  });
  document.getElementById("c-btn-del-typed")?.addEventListener("click", async function(){
    var ok = await barecn.confirmDelete({ itemName: "production-db", confirmationText: "DELETE" });
    if (out) out.textContent = "Result: " + (ok ? "confirmed DELETE" : "cancelled");
  });
})();`,
		SnippetAttr: `const ok = await barecn.confirmDelete({
  itemName: "production-db",
  confirmationText: "DELETE"
});
// Also available:
// await barecn.alert({ title: "Saved", description: "All changes synced." });
// await barecn.confirm({ title: "Publish?", confirmLabel: "Publish" });`,
		APIRows: []APIRow{
			{"barecn.alert(opts)", "Promise<boolean>", "Single-button responsive notice dialog."},
			{"barecn.confirm(opts)", "Promise<boolean>", "Two-button confirmation returning true/false."},
			{"barecn.confirmDelete(opts)", "Promise<boolean>", "Destructive delete confirmation with optional itemName & confirmationText guard."},
		},
	},
	{
		Slug:         "command",
		Name:         "Command / Spotlight",
		ShortName:    "Command",
		Category:     "Overlays & Feedback",
		CategorySlug: "overlays",
		Description:  "Native <dialog> command palette with ⌘K/Ctrl+K shortcut, live keyword filtering, keyboard navigation, and mobile sheet layout.",
		Behavior:     "Native <dialog> command palette with Cmd+K/Ctrl+K shortcut, live keyword search, automatic empty-group hiding, Arrow/Enter/Esc keyboard nav, and mobile bottom-sheet positioning.",
		Keywords:     "command spotlight palette cmd k search keyboard modal",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-3">
  <button type="button" class="btn" data-variant="outline" data-bare-open="c-demo-command">
    <span>Open Command Palette</span>
    <kbd class="kbd text-[10px]">⌘K</kbd>
  </button>
  <span class="text-xs text-muted-foreground">Or press <kbd class="kbd">⌘</kbd> <kbd class="kbd">K</kbd> anywhere on the page.</span>
</div>
<dialog id="c-demo-command" data-bare-command>
  <div class="bare-command-box">
    <div class="bare-command-input-wrap">
      <input class="bare-command-input" type="search" placeholder="Type a command or search..." />
    </div>
    <div class="bare-command-list">
      <div class="bare-command-group">
        <div class="bare-command-group-label">Quick Actions</div>
        <button type="button" class="bare-command-item" data-keywords="theme dark light" onclick="barecn.toggleTheme()"><span>Toggle Dark Mode</span><kbd class="kbd">T</kbd></button>
        <button type="button" class="bare-command-item" data-keywords="mobile sheet responsive" onclick="barecn.toggleForceMobile()"><span>Toggle Mobile Sheet Mode</span><kbd class="kbd">M</kbd></button>
        <button type="button" class="bare-command-item" data-keywords="toast notification" onclick="barecn.toast({title:'Command executed', category:'success'})"><span>Trigger Success Toast</span></button>
      </div>
      <div data-command-empty hidden class="py-8 text-center text-xs text-muted-foreground">No commands found.</div>
    </div>
  </div>
</dialog>`,
		SnippetAttr: `<dialog id="spotlight" data-bare-command data-shortcut>
  <div class="bare-command-box">
    <div class="bare-command-input-wrap">
      <input class="bare-command-input" type="search" placeholder="Search commands..." />
    </div>
    <div class="bare-command-list">
      <div class="bare-command-group">
        <div class="bare-command-group-label">Actions</div>
        <button type="button" class="bare-command-item" data-keywords="theme dark light">Toggle Theme</button>
      </div>
      <div data-command-empty hidden class="py-6 text-center text-xs text-muted-foreground">No results.</div>
    </div>
  </div>
</dialog>`,
		SnippetTag: `<bare-command id="spotlight" shortcut>
  <dialog>
    <div class="bare-command-box">
      <div class="bare-command-input-wrap">
        <input class="bare-command-input" type="search" placeholder="Search commands..." aria-label="Search commands" />
      </div>
      <div class="bare-command-list">
        <div class="bare-command-group">
          <div class="bare-command-group-label">Actions</div>
          <button type="button" class="bare-command-item" data-keywords="theme dark light">Toggle Theme</button>
        </div>
        <div data-command-empty hidden class="py-6 text-center text-xs text-muted-foreground">No results.</div>
      </div>
    </div>
  </dialog>
</bare-command>`,
		APIRows: []APIRow{
			{"data-bare-command", "boolean", "Activates live-filtered command palette behavior on <dialog>."},
			{"data-shortcut", "boolean", "Binds global ⌘K / Ctrl+K shortcut to toggle the palette."},
			{"data-keywords", "string", "Extra searchable keywords on each .bare-command-item."},
			{"data-command-empty", "boolean", "Element automatically unhidden when 0 items match."},
		},
	},
	{
		Slug:         "toast",
		Name:         "Toast Stack",
		ShortName:    "Toast",
		Category:     "Overlays & Feedback",
		CategorySlug: "overlays",
		Description:  "Stacked notifications with semantic category icons, hover-pause auto-dismiss, and inline action buttons.",
		Behavior:     "Stacked .toaster notifications with category icons (info, success, warning, error), hover-pause auto-dismiss, and optional action button.",
		Keywords:     "toast stack notification toaster alert feedback sonner",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap gap-2">
  <button type="button" class="btn" data-size="sm" onclick="barecn.toast({title:'Deployed to barecn.kitze.io', description:'All health checks passed.', category:'success'})">Success</button>
  <button type="button" class="btn" data-variant="outline" data-size="sm" onclick="barecn.toast({title:'Registry synced', description:'30 components indexed.', category:'info'})">Info</button>
  <button type="button" class="btn" data-variant="secondary" data-size="sm" onclick="barecn.toast({title:'Rate limit approaching', description:'85% of quota used.', category:'warning'})">Warning</button>
  <button type="button" class="btn" data-variant="destructive" data-size="sm" onclick="barecn.toast({title:'Build failed', description:'Check logs for details.', category:'error'})">Error</button>
  <button type="button" class="btn" data-variant="outline" data-size="sm" onclick="barecn.toast({title:'Draft archived', category:'info', action:{label:'Undo', onClick:()=>barecn.toast({title:'Restored draft', category:'success'})}})">With Action</button>
</div>`,
		SnippetAttr: `barecn.toast({
  title: "Draft archived",
  description: "Moved to trash.",
  category: "info",
  action: {
    label: "Undo",
    onClick: () => barecn.toast({ title: "Restored", category: "success" })
  }
});`,
		APIRows: []APIRow{
			{"barecn.toast(opts)", "() => void", "Shows a stacked toast and returns a manual dismiss function."},
			{"category", `"info" | "success" | "warning" | "error"`, "Sets semantic icon color and ARIA live politeness."},
			{"duration", "number (ms)", "Auto-dismiss delay (default 4000; 0 persists; pauses on hover)."},
			{"action", "{ label, onClick }", "Adds an outline action button inside the toast footer."},
		},
	},

	// =========================================================================
	// NAVIGATION & SEARCH (3)
	// =========================================================================
	{
		Slug:         "tab-panels",
		Name:         "TabPanels & Tabs",
		ShortName:    "TabPanels",
		Category:     "Navigation & Search",
		CategorySlug: "navigation",
		Description:  "Pairs ResponsiveSegmentedControl or standard ARIA tablists with smoothly animated content panels.",
		Behavior:     "Pairs data-bare-segmented-control or standard [role=\"tablist\"] with animated [role=\"tabpanel\"][data-panel=\"...\"] visibility.",
		Keywords:     "tab panels tabs segmented navigation aria tablist",
		Responsive:   true,
		PreviewHTML: `<div data-bare-tab-panels class="w-full max-w-md space-y-3">
  <div data-bare-segmented-control data-mobile-select="true" data-title="Choose Tab">
    <button type="button" role="tab" aria-selected="true" data-value="html">Pure HTML</button>
    <button type="button" role="tab" aria-selected="false" data-value="htmx">HTMX</button>
    <button type="button" role="tab" aria-selected="false" data-value="cli">shadcn CLI</button>
  </div>
  <div role="tabpanel" data-panel="html" class="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
    Zero build step required — include barecn CSS and JS once and write semantic HTML.
  </div>
  <div role="tabpanel" data-panel="htmx" hidden class="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
    MutationObserver automatically hydrates swapped HTMX, Turbo, and Go template partials.
  </div>
  <div role="tabpanel" data-panel="cli" hidden class="rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
    Install any primitive directly via <code class="font-mono text-xs text-foreground">npx shadcn@latest add</code>.
  </div>
</div>`,
		SnippetAttr: `<div data-bare-tab-panels>
  <div data-bare-segmented-control data-mobile-select="true">
    <button type="button" role="tab" aria-selected="true" data-value="overview">Overview</button>
    <button type="button" role="tab" aria-selected="false" data-value="code">Code</button>
  </div>
  <div role="tabpanel" data-panel="overview">Overview panel</div>
  <div role="tabpanel" data-panel="code" hidden>Code panel</div>
</div>`,
		SnippetTag: `<bare-tabs>
  <bare-segmented-control data-mobile-select="true">
    <button type="button" role="tab" aria-selected="true" data-value="overview">Overview</button>
    <button type="button" role="tab" aria-selected="false" data-value="code">Code</button>
  </bare-segmented-control>
  <div role="tabpanel" data-panel="overview">Overview panel</div>
  <div role="tabpanel" data-panel="code" hidden>Code panel</div>
</bare-tabs>`,
		APIRows: []APIRow{
			{"data-bare-tab-panels / data-bare-tabs", "boolean", "Connects tablist/segmented-control selection to [role=\"tabpanel\"] elements."},
			{"data-panel", "string", "Matches the tab's data-value or aria-controls identifier."},
			{"bare:tab-change", "CustomEvent", "Dispatched with { value } when the active panel switches."},
		},
	},
	{
		Slug:         "search-bar",
		Name:         "SearchBar & WithSearchBar",
		ShortName:    "SearchBar",
		Category:     "Navigation & Search",
		CategorySlug: "navigation",
		Description:  "Standalone clearable search bar plus in-place toolbar header swap that collapses cleanly on Escape.",
		Behavior:     "Toolbar content swaps in-place into an auto-focused search input; Esc clears and collapses back to the trigger.",
		Keywords:     "search bar with search bar filter toolbar clear input",
		Responsive:   false,
		PreviewHTML: `<div class="w-full max-w-md space-y-4">
  <div id="c-demo-wsb" data-bare-with-search-bar class="rounded-lg border border-border bg-card px-3 py-2">
    <div data-search-content>
      <span class="text-sm font-medium">Components <span id="c-wsb-count" class="text-muted-foreground">(5)</span></span>
      <button type="button" class="btn" data-variant="ghost" data-size="icon-sm" data-search-trigger aria-label="Search">🔍</button>
    </div>
    <div data-search-panel>
      <div class="bare-search-bar">
        <span class="bare-search-bar-icon">🔍</span>
        <input type="text" placeholder="Filter tags (Esc to close)..." />
        <button type="button" class="bare-search-clear" data-search-clear aria-label="Clear">✕</button>
      </div>
    </div>
  </div>
  <div id="c-wsb-list" class="flex flex-wrap gap-1.5">
    <span class="badge" data-variant="secondary">ResponsiveDialog</span>
    <span class="badge" data-variant="secondary">PickerPopover</span>
    <span class="badge" data-variant="secondary">Command</span>
    <span class="badge" data-variant="secondary">ThemeSwitch</span>
    <span class="badge" data-variant="secondary">MacWindow</span>
  </div>
</div>`,
		DemoScript: `document.getElementById("c-demo-wsb")?.addEventListener("bare:search", function (e) {
  var q = (e.detail.value || "").trim().toLowerCase();
  var items = document.querySelectorAll("#c-wsb-list .badge");
  var shown = 0;
  items.forEach(function (el) {
    var m = !q || el.textContent.toLowerCase().indexOf(q) !== -1;
    el.hidden = !m;
    if (m) shown++;
  });
  var cnt = document.getElementById("c-wsb-count");
  if (cnt) cnt.textContent = "(" + shown + ")";
});`,
		SnippetAttr: `<div data-bare-with-search-bar>
  <div data-search-content>
    <span>Items</span>
    <button type="button" data-search-trigger aria-label="Search">🔍</button>
  </div>
  <div data-search-panel>
    <div class="bare-search-bar">
      <input type="text" placeholder="Filter..." />
      <button type="button" class="bare-search-clear" data-search-clear aria-label="Clear">✕</button>
    </div>
  </div>
</div>`,
		APIRows: []APIRow{
			{"data-bare-search-bar", "boolean", "Standalone clearable search input emitting bare:search."},
			{"data-bare-with-search-bar", "boolean", "Swaps [data-search-content] and [data-search-panel] in place."},
			{"bare:search", "CustomEvent", "Emits { value } on every input/clear change."},
		},
	},
	{
		Slug:         "scrolling-header",
		Name:         "ScrollingHeader & PageHeader",
		ShortName:    "ScrollingHeader",
		Category:     "Navigation & Search",
		CategorySlug: "navigation",
		Description:  "Scroll-aware sticky frosted header tracking data-scrolled=\"true|false\" plus a balanced 3-slot PageHeader bar.",
		Behavior:     "Sticky header tracks window.scrollY > threshold via data-scrolled=\"true|false\" with frosted backdrop; .bare-page-header gives a 3-slot left/mid/right layout.",
		Keywords:     "scrolling header page header sticky navbar frosted bar",
		Responsive:   false,
		PreviewHTML: `<div class="w-full space-y-3">
  <div class="bare-page-header">
    <div class="bare-page-header-left">
      <span class="bare-badge" data-color="emerald" data-size="xs">v1.0</span>
      <span class="text-sm font-semibold">barecn</span>
    </div>
    <div class="bare-page-header-mid text-xs text-muted-foreground">Centered Nav Slot</div>
    <div class="bare-page-header-right">
      <button type="button" class="btn" data-size="sm">Deploy</button>
    </div>
  </div>
  <p class="text-xs text-muted-foreground">The top navigation bar of this page uses <code class="font-mono">data-bare-scrolling-header data-threshold="24"</code>.</p>
</div>`,
		SnippetAttr: `<header data-bare-scrolling-header data-threshold="24">...</header>
<div class="bare-page-header">
  <div class="bare-page-header-left">Brand</div>
  <div class="bare-page-header-mid">Navigation</div>
  <div class="bare-page-header-right"><button type="button" class="btn" data-size="sm">Action</button></div>
</div>`,
		APIRows: []APIRow{
			{"data-bare-scrolling-header", "boolean", "Toggles data-scrolled=\"true|false\" once window.scrollY crosses threshold."},
			{"data-threshold", "number (px)", "Scroll threshold in pixels (default 24)."},
			{".bare-page-header", "CSS class", "3-column grid (1fr auto 1fr) with -left, -mid, and -right slots."},
		},
	},

	// =========================================================================
	// PICKERS (2)
	// =========================================================================
	{
		Slug:         "emoji-icon-picker",
		Name:         "EmojiIconPicker",
		ShortName:    "EmojiIconPicker",
		Category:     "Pickers",
		CategorySlug: "pickers",
		Description:  "Zero-dependency Emoji + inline Lucide Icon + color swatch picker in a responsive popover/mobile sheet.",
		Behavior:     "Zero-dependency Emoji + inline Lucide Icon + color swatch picker in a responsive popover/mobile sheet with synced hidden form input.",
		Keywords:     "emoji icon picker color swatch lucide zero dependency",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-3">
  <div id="c-demo-eip" data-bare-emoji-icon-picker data-name="identity" data-kind="emoji" data-value="🚀" data-label="Workspace Icon" data-title="Pick Identity"></div>
  <span class="font-mono text-xs text-muted-foreground">Picked: <strong id="c-eip-out" class="text-foreground">emoji:🚀</strong></span>
</div>`,
		DemoScript: `document.getElementById("c-demo-eip")?.addEventListener("bare:change", function (e) {
  var out = document.getElementById("c-eip-out");
  if (out) out.textContent = e.detail.kind + ":" + e.detail.value;
});`,
		SnippetAttr: `<div data-bare-emoji-icon-picker data-name="icon" data-kind="emoji" data-value="🚀" data-title="Pick Identity"></div>`,
		APIRows: []APIRow{
			{"data-bare-emoji-icon-picker", "boolean", "Combined Emoji + inline SVG Icon + color swatch picker."},
			{"data-kind", `"emoji" | "icon"`, "Initial tab and selected kind."},
			{"data-value / data-color", "string / hex", "Initial emoji or icon key and tint color."},
			{"bare:change", "CustomEvent", "Emits { kind, value, color }."},
		},
	},
	{
		Slug:         "emoji-picker",
		Name:         "EmojiPicker & IconPicker",
		ShortName:    "Emoji & IconPicker",
		Category:     "Pickers",
		CategorySlug: "pickers",
		Description:  "Single-mode emoji-only or Lucide icon + color swatch pickers with desktop popover and mobile bottom sheet.",
		Behavior:     "Single-mode emoji-only or Lucide icon + color swatch pickers with desktop popover and mobile bottom sheet.",
		Keywords:     "emoji picker icon picker lucide color swatch single mode",
		Responsive:   true,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-3">
  <div data-bare-emoji-picker data-value="🔥" data-label="Emoji" data-title="Choose Emoji"></div>
  <div data-bare-icon-picker data-value="sparkles" data-color="#7c3aed" data-title="Choose Icon"></div>
</div>`,
		SnippetAttr: `<div data-bare-emoji-picker data-value="🔥"></div>
<div data-bare-icon-picker data-value="sparkles" data-color="#7c3aed"></div>`,
		APIRows: []APIRow{
			{"data-bare-emoji-picker", "boolean", "Single-mode searchable emoji picker."},
			{"data-bare-icon-picker", "boolean", "Single-mode searchable inline Lucide icon + swatch picker."},
			{"bare:change", "CustomEvent", "Emits { kind, value, color }."},
		},
	},

	// =========================================================================
	// FORMS & INPUTS (5)
	// =========================================================================
	{
		Slug:         "input",
		Name:         "Input",
		ShortName:    "Input",
		Category:     "Forms & Inputs",
		CategorySlug: "forms",
		Description:  "Styled HTML input with left/right affix slots and automatic live clear button.",
		Behavior:     "Semantic .input wrapped in .bare-input-wrap with left/right icon slots and automatic live clear button.",
		Keywords:     "input text field affixes clear button icon form",
		Responsive:   false,
		PreviewHTML: `<div class="w-full max-w-sm space-y-3">
  <div class="bare-input-wrap" data-bare-input-clear>
    <span class="bare-input-left">🔍</span>
    <input class="input" type="text" value="barecn.kitze.io" placeholder="Search domain..." aria-label="Domain" />
    <span class="bare-input-right">
      <button type="button" class="bare-input-clear" data-clear-btn aria-label="Clear">✕</button>
    </span>
  </div>
  <div class="bare-input-wrap">
    <span class="bare-input-left text-xs font-mono">https://</span>
    <input class="input !pl-16" type="text" placeholder="your-app.com" aria-label="Website URL" />
  </div>
</div>`,
		SnippetAttr: `<div class="bare-input-wrap" data-bare-input-clear>
  <span class="bare-input-left">🔍</span>
  <input class="input" type="text" value="barecn.kitze.io" aria-label="Domain" />
  <span class="bare-input-right">
    <button type="button" class="bare-input-clear" data-clear-btn aria-label="Clear">✕</button>
  </span>
</div>`,
		APIRows: []APIRow{
			{".bare-input-wrap", "CSS class", "Positions .bare-input-left and .bare-input-right slots around .input."},
			{"data-bare-input-clear", "boolean", "Auto-toggles [data-clear-btn] visibility and clears + refocuses input on click."},
		},
	},
	{
		Slug:         "labeled-checkbox",
		Name:         "LabeledCheckbox",
		ShortName:    "LabeledCheckbox",
		Category:     "Forms & Inputs",
		CategorySlug: "forms",
		Description:  "Native HTML checkbox wrapped in an accessible aligned label control with zero JS overhead.",
		Behavior:     "Pure-CSS native <input type=\"checkbox\" class=\"input\"> paired with .bare-labeled-control.",
		Keywords:     "labeled checkbox form control input native",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-col gap-2.5">
  <label class="bare-labeled-control">
    <input type="checkbox" class="input" checked />
    <span>Include shadcn registry JSON</span>
  </label>
  <label class="bare-labeled-control">
    <input type="checkbox" class="input" />
    <span>Enable strict TypeScript checks</span>
  </label>
</div>`,
		SnippetAttr: `<label class="bare-labeled-control">
  <input type="checkbox" class="input" checked />
  <span>Enable automatic mobile sheets</span>
</label>`,
		APIRows: []APIRow{
			{".bare-labeled-control", "CSS class", "Inline-flex accessible label wrapper for native checkbox & switch inputs."},
			{".input", "CSS class", "Styled native checkbox appearance with dark mode & focus ring."},
		},
	},
	{
		Slug:         "labeled-switch",
		Name:         "LabeledSwitch",
		ShortName:    "LabeledSwitch",
		Category:     "Forms & Inputs",
		CategorySlug: "forms",
		Description:  "Zero-JS native checkbox rendered as an accessible ARIA switch toggle with aligned label.",
		Behavior:     "Pure-CSS native <input type=\"checkbox\" class=\"input\" role=\"switch\"> inside .bare-labeled-control.",
		Keywords:     "labeled switch toggle boolean form native",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-col gap-2.5">
  <label class="bare-labeled-control">
    <input type="checkbox" class="input" role="switch" checked />
    <span>Automatic dark mode sync</span>
  </label>
  <label class="bare-labeled-control">
    <input type="checkbox" class="input" role="switch" />
    <span>Email deploy notifications</span>
  </label>
</div>`,
		SnippetAttr: `<label class="bare-labeled-control">
  <input type="checkbox" class="input" role="switch" checked />
  <span>Automatic dark mode sync</span>
</label>`,
		APIRows: []APIRow{
			{"role=\"switch\"", "ARIA attr", "Transforms .input[type=checkbox] into a tactile pill toggle switch."},
			{".bare-labeled-control", "CSS class", "Clickable label alignment wrapper."},
		},
	},
	{
		Slug:         "radio-group",
		Name:         "RadioGroup",
		ShortName:    "RadioGroup",
		Category:     "Forms & Inputs",
		CategorySlug: "forms",
		Description:  "Zero-JS native HTML radio groups supporting vertical and horizontal orientations.",
		Behavior:     "Pure-CSS .bare-radio-group with data-orientation=\"horizontal\" and .bare-radio-item labels.",
		Keywords:     "radio group choice option horizontal vertical form",
		Responsive:   false,
		PreviewHTML: `<div class="bare-radio-group" data-orientation="horizontal">
  <label class="bare-radio-item"><input type="radio" class="input" name="c-plan" value="hobby" checked /><span>Hobby</span></label>
  <label class="bare-radio-item"><input type="radio" class="input" name="c-plan" value="pro" /><span>Pro</span></label>
  <label class="bare-radio-item"><input type="radio" class="input" name="c-plan" value="enterprise" /><span>Enterprise</span></label>
</div>`,
		SnippetAttr: `<div class="bare-radio-group" data-orientation="horizontal">
  <label class="bare-radio-item"><input type="radio" class="input" name="plan" value="hobby" checked /><span>Hobby</span></label>
  <label class="bare-radio-item"><input type="radio" class="input" name="plan" value="pro" /><span>Pro</span></label>
</div>`,
		APIRows: []APIRow{
			{".bare-radio-group", "CSS class", "Flex container for native radio options."},
			{"data-orientation", `"vertical" | "horizontal"`, "Switches between stacked and inline wrapping layout."},
			{".bare-radio-item", "CSS class", "Aligned label wrapper for each radio input."},
		},
	},
	{
		Slug:         "custom-button",
		Name:         "CustomButton",
		ShortName:    "CustomButton",
		Category:     "Forms & Inputs",
		CategorySlug: "forms",
		Description:  "Button variants with semantic data-color palettes and pure-CSS data-loading=\"true\" inline spinner.",
		Behavior:     "Extends .btn with semantic data-color variants (blue, emerald, violet, amber, rose) and pure-CSS data-loading=\"true\" spinner.",
		Keywords:     "custom button loading color variant cta primary",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-2">
  <button type="button" class="btn bare-btn">Default</button>
  <button type="button" class="btn bare-btn" data-color="blue">Blue</button>
  <button type="button" class="btn bare-btn" data-color="emerald">Emerald</button>
  <button type="button" class="btn bare-btn" data-color="violet">Violet</button>
  <button type="button" class="btn bare-btn" data-color="amber">Amber</button>
  <button type="button" class="btn bare-btn" data-color="rose">Rose</button>
  <button type="button" class="btn bare-btn" data-loading="true" disabled>Deploying...</button>
</div>`,
		SnippetAttr: `<button type="button" class="btn bare-btn" data-color="violet">Deploy</button>
<button type="button" class="btn bare-btn" data-loading="true" disabled>Saving...</button>`,
		APIRows: []APIRow{
			{".btn.bare-btn", "CSS class", "Enhanced button with tactile press scale and color/loading support."},
			{"data-color", `"blue" | "emerald" | "violet" | "amber" | "rose"`, "Semantic button color palette."},
			{"data-loading", `"true"`, "Renders a pure-CSS inline spinner and disables pointer events."},
		},
	},

	// =========================================================================
	// PRIMITIVES & DISPLAY (9)
	// =========================================================================
	{
		Slug:         "custom-badge",
		Name:         "CustomBadge & ProBadge",
		ShortName:    "CustomBadge",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "Pure-CSS semantic badges in soft, solid, and outline appearances across 8 colors plus gradient ProBadge.",
		Behavior:     "Pure-CSS semantic badges in soft, solid, and outline appearances across 8 colors plus gradient ProBadge.",
		Keywords:     "custom badge pro badge pill status label soft solid outline",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-2">
  <span class="bare-badge" data-color="emerald" data-appearance="soft">Healthy</span>
  <span class="bare-badge" data-color="blue" data-appearance="solid">v1.0</span>
  <span class="bare-badge" data-color="amber" data-appearance="outline">Beta</span>
  <span class="bare-badge" data-color="violet">Registry</span>
  <span class="bare-badge" data-color="red" data-appearance="soft">Deprecated</span>
  <span class="bare-pro-badge">✦ PRO</span>
</div>`,
		SnippetAttr: `<span class="bare-badge" data-color="emerald" data-appearance="solid">Live</span>
<span class="bare-badge" data-color="amber" data-appearance="outline">Beta</span>
<span class="bare-pro-badge">✦ PRO</span>`,
		APIRows: []APIRow{
			{".bare-badge", "CSS class", "Semantic status badge with automatic dark-mode contrast."},
			{"data-color", `"zinc" | "blue" | "emerald" | "amber" | "red" | "violet" | "pink" | "cyan"`, "Sets the badge accent color."},
			{"data-appearance", `"soft" | "solid" | "outline"`, "Controls background fill and border style."},
			{".bare-pro-badge", "CSS class", "Gradient pill badge for pro/featured tags."},
		},
	},
	{
		Slug:         "theme-switch",
		Name:         "ThemeSwitch",
		ShortName:    "ThemeSwitch",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "Pure-CSS twinkling-stars sky slider or minimal icon button that syncs html.dark and localStorage.",
		Behavior:     "Pure-CSS twinkling-stars slider or minimal icon toggle that syncs html.dark, persists localStorage(\"barecn-theme\"), and emits bare:theme-change.",
		Keywords:     "theme switch slider minimal dark light mode toggle",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-4">
  <button type="button" data-bare-theme-switch data-variant="slider"></button>
  <button type="button" data-bare-theme-switch data-variant="minimal"></button>
  <span class="font-mono text-xs text-muted-foreground">Active: <strong id="c-theme-out" class="text-foreground">light</strong></span>
</div>`,
		DemoScript: `(function(){
  var sync = function(){ var e = document.getElementById("c-theme-out"); if (e) e.textContent = document.documentElement.classList.contains("dark") ? "dark" : "light"; };
  sync();
  window.addEventListener("bare:theme-change", sync);
})();`,
		SnippetAttr: `<button type="button" data-bare-theme-switch data-variant="slider"></button>
<button type="button" data-bare-theme-switch data-variant="minimal"></button>`,
		SnippetTag: `<bare-theme-switch variant="slider"></bare-theme-switch>`,
		APIRows: []APIRow{
			{"data-bare-theme-switch", "boolean", "Hydrates button into an animated light/dark theme toggle."},
			{"data-variant", `"slider" | "minimal"`, "Chooses twinkling-stars sky slider or compact icon button."},
			{"barecn.setTheme / toggleTheme", "JS API", "Programmatically sets \"light\" or \"dark\" and fires bare:theme-change."},
		},
	},
	{
		Slug:         "mac-window",
		Name:         "MacWindow",
		ShortName:    "MacWindow",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "Pure-CSS macOS showcase window frame with traffic lights in dark and light themes.",
		Behavior:     "Pure-CSS macOS showcase window frame with traffic lights in dark (default) and light themes.",
		Keywords:     "mac window macos traffic lights frame chrome showcase",
		Responsive:   false,
		PreviewHTML: `<div class="bare-mac-window w-full max-w-md">
  <div class="bare-mac-titlebar">
    <div class="bare-mac-lights">
      <span class="bare-mac-light" data-dot="red"></span>
      <span class="bare-mac-light" data-dot="yellow"></span>
      <span class="bare-mac-light" data-dot="green"></span>
    </div>
    <div class="bare-mac-title">terminal — zsh</div>
  </div>
  <div class="p-4 font-mono text-xs leading-relaxed">
    <div class="text-lime-400">$ npx shadcn@latest add https://barecn.kitze.io/r/responsive-dialog.json</div>
    <div class="text-zinc-400 mt-1">✔ Installed barecn/barecn.min.css</div>
    <div class="text-zinc-400">✔ Installed barecn/barecn.min.js</div>
    <div class="text-zinc-400">✔ Installed barecn/components/responsive-dialog.html</div>
  </div>
</div>`,
		SnippetAttr: `<div class="bare-mac-window">
  <div class="bare-mac-titlebar">
    <div class="bare-mac-lights">
      <span class="bare-mac-light" data-dot="red"></span>
      <span class="bare-mac-light" data-dot="yellow"></span>
      <span class="bare-mac-light" data-dot="green"></span>
    </div>
    <div class="bare-mac-title">terminal — zsh</div>
  </div>
  <div class="p-4">Window content</div>
</div>`,
		APIRows: []APIRow{
			{".bare-mac-window", "CSS class", "Dark macOS window container (add data-theme=\"light\" for light mode)."},
			{".bare-mac-titlebar / .bare-mac-lights", "CSS class", "Top titlebar chrome and red/yellow/green traffic lights."},
		},
	},
	{
		Slug:         "spinner",
		Name:         "Spinners",
		ShortName:    "Spinners",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "Pure-CSS loading spinners in xs/sm/md/lg sizes, container-filling loader, and full-page overlay.",
		Behavior:     "Pure-CSS spinners in xs/sm/md/lg sizes, container-filling loader, and blurred full-viewport loading overlay.",
		Keywords:     "spinner loading indicator fill height full page",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-5">
  <span class="bare-spinner" data-size="xs"></span>
  <span class="bare-spinner" data-size="sm"></span>
  <span class="bare-spinner" data-size="md"></span>
  <span class="bare-spinner" data-size="lg"></span>
  <button type="button" class="btn" data-variant="outline" data-size="sm" id="c-btn-fullspin">Preview FullPageSpinner (1.2s)</button>
</div>`,
		DemoScript: `document.getElementById("c-btn-fullspin")?.addEventListener("click", function () {
  var ov = document.createElement("div");
  ov.className = "bare-full-page-spinner";
  ov.innerHTML = '<span class="bare-spinner" data-size="lg"></span><span class="text-sm font-medium">Loading workspace...</span>';
  document.body.appendChild(ov);
  setTimeout(function () { ov.remove(); }, 1200);
});`,
		SnippetAttr: `<span class="bare-spinner" data-size="md"></span>
<div class="bare-fill-height-spinner">
  <span class="bare-spinner" data-size="lg"></span>
  <span class="text-xs">Loading...</span>
</div>`,
		APIRows: []APIRow{
			{".bare-spinner", "CSS class", "Pure-CSS currentColor ring spinner."},
			{"data-size", `"xs" | "sm" | "md" | "lg"`, "Controls spinner diameter and border stroke."},
			{".bare-fill-height-spinner / .bare-full-page-spinner", "CSS class", "Centered container loader or fixed frosted viewport overlay."},
		},
	},
	{
		Slug:         "kbd",
		Name:         "Kbd & Shortcuts",
		ShortName:    "Kbd",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "Pure-CSS keycap badges and aligned keyboard shortcut list rows.",
		Behavior:     "Pure-CSS keycap badge groups and aligned keyboard shortcut list rows built on <kbd class=\"kbd\">.",
		Keywords:     "kbd keyboard shortcuts keycap hotkeys list",
		Responsive:   false,
		PreviewHTML: `<div class="bare-kbd-list w-full max-w-sm">
  <div class="bare-kbd-row"><span>Command Palette</span><span class="bare-kbd-shortcuts"><kbd class="kbd">⌘</kbd><kbd class="kbd">K</kbd></span></div>
  <div class="bare-kbd-row"><span>Bypass Delete Confirm</span><span class="bare-kbd-shortcuts"><kbd class="kbd">⌘</kbd><kbd class="kbd">Click</kbd></span></div>
  <div class="bare-kbd-row"><span>Dismiss Active Overlay</span><span class="bare-kbd-shortcuts"><kbd class="kbd">Esc</kbd></span></div>
</div>`,
		SnippetAttr: `<div class="bare-kbd-list">
  <div class="bare-kbd-row">
    <span>Command Palette</span>
    <span class="bare-kbd-shortcuts"><kbd class="kbd">⌘</kbd><kbd class="kbd">K</kbd></span>
  </div>
</div>`,
		APIRows: []APIRow{
			{".kbd", "CSS class", "Tactile keycap pill for <kbd> elements."},
			{".bare-kbd-list / .bare-kbd-row", "CSS class", "Vertical shortcut table with dashed separators."},
			{".bare-kbd-shortcuts", "CSS class", "Inline keycap cluster container."},
		},
	},
	{
		Slug:         "display",
		Name:         "GradientText, HoverableIcon & Favicon",
		ShortName:    "Gradient & Display",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "Pure-CSS display helpers for gradient headlines, subtle hoverable icon buttons, and squircle app icons.",
		Behavior:     "Pure-CSS display utilities for gradient headings, hoverable icon buttons, and squircle app icons.",
		Keywords:     "gradient text hoverable icon favicon image squircle display",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-5">
  <span class="bare-gradient-text text-xl" data-preset="ocean">Zero-React UI</span>
  <span class="bare-gradient-text text-xl" data-preset="emerald">Pure HTML</span>
  <div class="bare-favicon-image" style="--fav-size:44px;--fav-from:#84cc16;--fav-to:#10b981"><span class="font-bold text-lg">b</span></div>
  <button type="button" class="bare-hoverable-icon" data-bare-tooltip="Star component" aria-label="Star">★</button>
</div>`,
		SnippetAttr: `<span class="bare-gradient-text" data-preset="ocean">Zero-React UI</span>
<div class="bare-favicon-image" style="--fav-size:44px;--fav-from:#3b82f6;--fav-to:#06b6d4">b</div>
<button type="button" class="bare-hoverable-icon" data-bare-tooltip="Share">↗</button>`,
		APIRows: []APIRow{
			{".bare-gradient-text", "CSS class", "Background-clipped gradient text (data-preset=\"ocean|emerald\")."},
			{".bare-favicon-image", "CSS class", "Squircle icon container using --fav-size, --fav-from, --fav-to."},
			{".bare-hoverable-icon", "CSS class", "Compact ghost icon button with micro-lift hover state."},
		},
	},
	{
		Slug:         "social-login-button",
		Name:         "SocialLoginButton",
		ShortName:    "SocialLoginButton",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "OAuth provider sign-in buttons for GitHub, Google, Apple, and X in neutral or branded themes.",
		Behavior:     "Inline SVG OAuth provider buttons (GitHub, Google, Apple, X) with optional data-brand=\"true\" styling.",
		Keywords:     "social login button oauth github google apple x auth",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-2.5">
  <button type="button" class="bare-social-btn" data-provider="github" data-brand="true" onclick="barecn.toast({title:'GitHub OAuth', category:'info'})">Continue with GitHub</button>
  <button type="button" class="bare-social-btn" data-provider="google" onclick="barecn.toast({title:'Google OAuth', category:'info'})">Continue with Google</button>
  <button type="button" class="bare-social-btn" data-provider="apple" data-brand="true" onclick="barecn.toast({title:'Apple OAuth', category:'info'})">Continue with Apple</button>
</div>`,
		SnippetAttr: `<button type="button" class="bare-social-btn" data-provider="github" data-brand="true">Continue with GitHub</button>
<button type="button" class="bare-social-btn" data-provider="google">Continue with Google</button>`,
		APIRows: []APIRow{
			{".bare-social-btn", "CSS class", "Consistent OAuth button height, padding, and hover transitions."},
			{"data-provider", `"github" | "google" | "apple" | "x"`, "Provider identifier."},
			{"data-brand", `"true"`, "Switches to official provider background & foreground colors."},
		},
	},
	{
		Slug:         "polar-checkout-button",
		Name:         "PolarCheckoutButton",
		ShortName:    "PolarCheckoutButton",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "High-contrast pill checkout CTA button with hover lift and built-in data-loading spinner support.",
		Behavior:     "Pill checkout CTA (.bare-polar-btn.bare-btn) supporting tactile hover lift and pure-CSS data-loading=\"true\".",
		Keywords:     "polar checkout button buy cta payment commerce",
		Responsive:   false,
		PreviewHTML: `<div class="flex flex-wrap items-center gap-3">
  <button type="button" class="bare-polar-btn bare-btn" onclick="barecn.toast({title:'Opening checkout...', category:'success'})">Buy License — $29</button>
  <button type="button" class="bare-polar-btn bare-btn" data-loading="true" disabled>Redirecting...</button>
</div>`,
		SnippetAttr: `<button type="button" class="bare-polar-btn bare-btn">Buy License — $29</button>`,
		APIRows: []APIRow{
			{".bare-polar-btn.bare-btn", "CSS class", "High-contrast pill CTA with shadow depth and scale feedback."},
			{"data-loading", `"true"`, "Displays inline loading spinner while redirecting to checkout."},
		},
	},
	{
		Slug:         "accordion",
		Name:         "SimpleAccordion",
		ShortName:    "SimpleAccordion",
		Category:     "Primitives & Display",
		CategorySlug: "primitives",
		Description:  "Zero-JS semantic disclosure accordion built purely on native HTML <details> and <summary>.",
		Behavior:     "Zero-JS disclosure accordion built on semantic HTML <section class=\"accordion\"><details><summary>.",
		Keywords:     "simple accordion details summary disclosure faq zero js",
		Responsive:   false,
		PreviewHTML: `<section class="accordion w-full max-w-md">
  <details open>
    <summary><span>Does barecn require React?</span></summary>
    <p class="text-sm text-muted-foreground pb-3">No. Zero React, zero Shadow DOM, zero runtime dependencies — works in Go, Rails, HTMX, Astro, PHP, or static HTML.</p>
  </details>
  <details>
    <summary><span>Can I install via the shadcn CLI?</span></summary>
    <p class="text-sm text-muted-foreground pb-3">Yes. Run <code class="font-mono text-xs">npx shadcn@latest add https://barecn.kitze.io/r/accordion.json</code>.</p>
  </details>
</section>`,
		SnippetAttr: `<section class="accordion">
  <details>
    <summary><span>Does barecn require React?</span></summary>
    <p>No — pure HTML, Tailwind v4, and a 12 KB zero-dependency runtime.</p>
  </details>
</section>`,
		APIRows: []APIRow{
			{"section.accordion", "HTML + CSS", "Zero-JS accordion styling native <details> and <summary> elements."},
			{"open", "HTML attr", "Expands a disclosure item by default."},
		},
	},
}

var catalogBySlug map[string]int
var catalogGroups []CategoryGroup

func init() {
	catalogBySlug = make(map[string]int, len(catalog))
	groupIdx := make(map[string]int)
	for i, c := range catalog {
		catalogBySlug[c.Slug] = i
		gi, ok := groupIdx[c.CategorySlug]
		if !ok {
			gi = len(catalogGroups)
			groupIdx[c.CategorySlug] = gi
			catalogGroups = append(catalogGroups, CategoryGroup{
				Name: c.Category,
				Slug: c.CategorySlug,
			})
		}
		catalogGroups[gi].Components = append(catalogGroups[gi].Components, c)
	}
}

func findComponent(slug string) (Component, int, bool) {
	idx, ok := catalogBySlug[slug]
	if !ok {
		return Component{}, -1, false
	}
	return catalog[idx], idx, true
}
