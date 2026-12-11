# kitze-ui-basecoat (Experimental — Do Not Ship)

Zero-React `ui.kitze` component primitives built on **Tailwind CSS v4 + Basecoat UI (`basecoat-css`) + Native `<dialog>` + Popover API + tiny zero-dependency Custom Elements**.

## Component Inventory: React `kitze-ui` / `kitze-ui-registry` → Non-React Basecoat

| `kitze-ui` / `ui.kitze` Component | Old React Stack | Non-React Basecoat + Web Platform Equivalent |
| --- | --- | --- |
| `ResponsiveDialog` / `ResponsiveModal` / `BottomDrawer` | `@radix-ui/react-dialog` + `@base-ui/react/drawer` / `vaul` + `useKitzeUI().isMobile` | `<kitze-responsive-drawer>` — single `<dialog>` markup: centered modal (`>= 768px`), 1:1 swipe-to-dismiss bottom sheet (`< 768px`), native focus trap & `Escape` |
| `SimpleDialog` / `AlertDialog` / `Modal` | `@radix-ui/react-dialog`, `@radix-ui/react-alert-dialog` | Native `<dialog class="dialog">` / `<kitze-responsive-drawer>` |
| `ResponsiveDropdownMenu` / `SimpleDropdownMenu` / `CommonMenuItemDelete` | `@radix-ui/react-dropdown-menu` + `BottomDrawerMenu` | `<kitze-dropdown>` using native Popover API (`popover="auto"`) + inline two-step `Delete -> Sure?` + `⌘/Ctrl+click` bypass |
| `SimplePopover` / `CustomPopover` | `@radix-ui/react-popover` + `@floating-ui` | `<kitze-popover>` using native Popover API + smart viewport positioning |
| `CustomTabs` / `TabPanels` | `@radix-ui/react-tabs` | `<kitze-tabs>` (roving `tabindex`, Arrow/Home/End keyboard nav) |
| `SegmentedControl` / `ResponsiveSegmentedControl` | `tailwind-variants` + `useKitzeUI` + `SimpleSelect` | `<kitze-segmented-control>` with smooth CSS-variable gliding pill indicator |
| `Command` / Spotlight | `cmdk` + `@radix-ui/react-dialog` | `<kitze-command shortcut>` (`⌘K`/`Ctrl+K` native `<dialog>`, live filter, arrow keys) |
| `Toast` / `Sonner` | `sonner` | `kitzeUI.toast()` + Basecoat `.toaster` / `.toast` stack |
| `ThemeSwitchSlider` / `ThemeSwitchMinimal` | `motion/react` (Framer Motion!) + `next-themes` | `<kitze-theme-switch variant="slider\|minimal">` — pure CSS twinkling stars & spring-like slide |
| `Accordion` / `SimpleAccordion` | `@radix-ui/react-accordion` | Native `<details>` / `<summary>` + Basecoat `.accordion` |
| `CustomButton`, `CustomBadge`, `CustomInput`, `Switch`, `Checkbox`, `Kbd`, `Alert`, `Card` | `cva`, `tailwind-variants`, Radix Switch/Checkbox | Pure Basecoat CSS classes (`.btn`, `.badge`, `.input`, `[role=switch]`, `.kbd`, `.alert`, `.card`) |

## Build & Measure

```bash
bun install
npm run build
```

See `dist/metrics.json` for exact raw, minified, gzipped, and brotli sizes.
