---
name: "Mod Updater"
description: "Standalone Wails desktop utility for scanning, checking Modrinth compatibility, resolving dependencies, and safely updating Minecraft mods folders."
colors:
  cobalt-primary: "#2563eb"
  cobalt-hover: "#1d4ed8"
  cobalt-soft: "rgba(37, 99, 235, 0.1)"
  cobalt-tint: "#eff6ff"
  cobalt-tint-hover: "#dbeafe"
  cobalt-deep-ink: "#1e40af"
  cobalt-notice-ink: "#1e3a8a"
  slate-canvas: "#f3f4f6"
  sheet-white: "#ffffff"
  surface-subtle: "#f9fafb"
  hairline-border: "#e5e7eb"
  input-border: "#d1d5db"
  placeholder-gray: "#6b7280"
  muted-slate: "#4b5563"
  slate-ink: "#111827"
  emerald-status: "#047857"
  emerald-surface: "#ecfdf5"
  amber-status: "#b45309"
  amber-surface: "#fffbeb"
  amber-notice-ink: "#78350f"
  crimson-status: "#b91c1c"
  crimson-surface: "#fef2f2"
  crimson-notice-ink: "#7f1d1d"
typography:
  headline:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    lineHeight: 1.25
    letterSpacing: "-0.02em"
  title:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 700
    lineHeight: 1.3
  body:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: 1.5
  body-compact:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: 1.45
  label:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 600
    lineHeight: 1.4
    letterSpacing: "0.06em"
  mono:
    fontFamily: "ui-monospace, \"SFMono-Regular\", Menlo, Consolas, monospace"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.4
rounded:
  sm: "6px"
  md: "8px"
  lg: "12px"
  pill: "999px"
spacing:
  1: "4px"
  2: "8px"
  3: "12px"
  4: "16px"
  5: "20px"
  6: "24px"
components:
  button-primary:
    backgroundColor: "{colors.cobalt-primary}"
    textColor: "{colors.sheet-white}"
    typography: "{typography.body-compact}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  button-primary-hover:
    backgroundColor: "{colors.cobalt-hover}"
    textColor: "{colors.sheet-white}"
  button-secondary:
    backgroundColor: "{colors.cobalt-tint}"
    textColor: "{colors.cobalt-deep-ink}"
    typography: "{typography.body-compact}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  button-secondary-hover:
    backgroundColor: "{colors.cobalt-tint-hover}"
  button-ghost:
    backgroundColor: "{colors.sheet-white}"
    textColor: "{colors.slate-ink}"
    typography: "{typography.body-compact}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  button-ghost-hover:
    backgroundColor: "{colors.surface-subtle}"
  button-danger:
    backgroundColor: "{colors.crimson-surface}"
    textColor: "{colors.crimson-status}"
    typography: "{typography.body-compact}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  config-pill:
    backgroundColor: "{colors.surface-subtle}"
    textColor: "{colors.slate-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "5px 12px"
  filter-pill:
    backgroundColor: "{colors.surface-subtle}"
    textColor: "{colors.muted-slate}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    padding: "4px 8px"
  filter-pill-active:
    backgroundColor: "{colors.slate-ink}"
    textColor: "{colors.sheet-white}"
  input-field:
    backgroundColor: "{colors.sheet-white}"
    textColor: "{colors.slate-ink}"
    typography: "{typography.body-compact}"
    rounded: "{rounded.md}"
    padding: "7px 12px"
  chip-size:
    backgroundColor: "{colors.surface-subtle}"
    textColor: "{colors.muted-slate}"
    typography: "{typography.label}"
    rounded: "{rounded.pill}"
    padding: "2px 8px"
  workbench-card:
    backgroundColor: "{colors.sheet-white}"
    rounded: "{rounded.lg}"
  drawer-panel:
    backgroundColor: "{colors.sheet-white}"
    width: "min(460px, 100vw)"
    height: "100%"
---

# Design System: Mod Updater

## Overview

**Creative North Star: "The Precision Mod Workbench"**

Mod Updater is a standalone Wails desktop utility built around a calm, high-density operational canvas inside a `1024×768` window. Rather than permanently splitting the screen between configuration forms and results, the system dedicates the full viewport to a crisp white manifest sheet resting on a cool slate ground, bounded by `1px` hairline borders and zero-fluff controls.

Every surface separates preparation from disk mutation. Secondary tasks—choosing the OS config `mods` folder, editing backup paths, inspecting staged backups, and viewing system diagnostics—live inside right-hand slide-over drawers so the top command bar and scannable mod manifest stay uncluttered during the core `Scan` → `Check Updates` → `Update` workflow. Confirmed visual rejections include permanent two-column settings/results split cards and all-in-one game launcher chrome.

**Key Characteristics:**
- Full-width manifest workbench (`max-width: 1120px`) paired with slide-over drawers (`min(460px, 100vw)`) for Settings, Backups, and Diagnostics.
- Crisp tonal layering (`#f3f4f6` ground, `#ffffff` sheets, `#f9fafb` recessed wells) and `1px` hairline dividers instead of resting drop shadows.
- System sans UI typography paired with tabular monospace paths, version tags, file sizes, and SHA-1 diagnostics.
- Single cobalt action accent guiding the active workflow step, with emerald, amber, and crimson strictly scoped to compatibility and safety states.

## Colors

A restrained cool-slate neutral hierarchy pairs with one cobalt action accent and three high-contrast semantic status palettes. Secondary and tertiary brand accents are omitted because the interface relies on a single primary action color.

### Primary
- **Cobalt Primary** (`cobalt-primary`): Drives the active workflow step button (`Scan`, `Check Updates`, or `Update`), dependency install button, brand icon tile, focus outlines, progress fills, and active folder shortcut pills.
- **Cobalt Hover** (`cobalt-hover`): Darkens primary buttons on pointer hover for crisp feedback.
- **Cobalt Soft** (`cobalt-soft`): Provides translucent tint fills for folder browser row hover states and `mods` directory badges.
- **Cobalt Tint & Hover** (`cobalt-tint`, `cobalt-tint-hover`): Used on `.secondary` workflow nudge buttons (`Check Updates` once scanned), dependency notice banners, and preflight update confirmation panels.
- **Cobalt Deep & Notice Ink** (`cobalt-deep-ink`, `cobalt-notice-ink`): Ensures legible contrast for text on `.secondary` buttons, update action badges, and missing-dependency notice banners.

### Neutral
- **Slate Canvas** (`slate-canvas`): Cool light-gray application backdrop (`body`).
- **Sheet White** (`sheet-white`): Elevated surface for `.topbar`, `.workbench`, `.drawer-panel`, ghost buttons, and inputs.
- **Surface Subtle** (`surface-subtle`): Recessed tint for `.config-pill`, `.inline-progress`, `.list-search`, `.filter-pill`, `.chip`, `.folder-browser`, drawer footers, and manifest row hover highlights.
- **Hairline Border** (`hairline-border`): Shared `1px` border and divider tone separating topbar, workbench rows, toolbar, and drawer headers/footers.
- **Input Border** (`input-border`): Slightly stronger `1px` stroke for text inputs, selects, browse buttons, ghost hover borders, and the inline folder browser frame.
- **Placeholder Gray** (`placeholder-gray`): Used exclusively for input placeholder text.
- **Muted Slate** (`muted-slate`): Secondary labels, mod match subtitles, metadata counters, file-size chips, and shortcut hints.
- **Slate Ink** (`slate-ink`): Primary headings, mod filenames, active filter pill background, and primary body copy.

### Semantic Status
- **Emerald Status & Surface** (`emerald-status`, `emerald-surface`): Marks `Up to date` compatibility rows, restored/up-to-date post-update badges, and the Settings `Saved` badge.
- **Amber Status, Surface & Notice Ink** (`amber-status`, `amber-surface`, `amber-notice-ink`): Signals compatibility version switches, mods queued for backup, stale scan/target warnings, config warning indicator dots, and `Unsaved changes` badges.
- **Crimson Status, Surface & Notice Ink** (`crimson-status`, `crimson-surface`, `crimson-notice-ink`): Signals pairwise mod conflicts, unmatched/error rows, scan/update error lists, validation alerts (`aria-invalid="true"`), and active operation `Cancel` danger buttons.

### Named Rules
**The Single Action Accent Rule.** Cobalt (`cobalt-primary`) highlights at most one active next workflow step (`Scan`, `Check Updates`, or `Update`), dependency installs, and focus states; inactive controls stay neutral.
**The Semantic Status Separation Rule.** Emerald, amber, and crimson are reserved strictly for compatibility states, preflight warnings, conflict alerts, and destructive cancellations—never for decorative chrome.

## Typography

**Display / UI Sans Font:** `-apple-system, BlinkMacSystemFont, "Segoe UI", system-ui, sans-serif` (native OS sans stack across macOS, Windows, and Linux)
**Body Font:** `-apple-system, BlinkMacSystemFont, "Segoe UI", system-ui, sans-serif`
**Label / Mono Font:** `ui-monospace, "SFMono-Regular", Menlo, Consolas, monospace`

**Character:** Compact native desktop typography keeps controls scannable in a `1024×768` window without webfont overhead, while tabular monospace formatting keeps version numbers, file sizes, paths, and SHA-1 digests aligned down long mod lists.

### Hierarchy
- **Headline** (`700`, `1.25rem`, `1.25`, `-0.02em`): Top command bar `h1` (`Mod Updater`), tight and compact so controls remain on a single row.
- **Title** (`700`, `1.125rem`, `1.3`): Slide-over drawer `h2` headings (`Settings`, `Backed-up mods`, `System Diagnostics`).
- **Body** (`400`, `0.9375rem`, `1.5`): Root document body scale.
- **Body Compact** (`400`–`600`, `0.875rem`, `1.45`): Buttons, form inputs and selects (`400`), form labels (`600`), mod row titles (`600`), notice cards, and empty-state guidance (`max-width: 52ch`).
- **Label** (`600`–`700`, `0.75rem`, `1.4`, `0.06em` uppercase on section keys): Status-bar labels (`700` uppercase), diagnostic field labels (uppercase), filter pills, size chips, compatibility sub-lines, and action badges (`700`).
- **Mono** (`500`, `0.75rem`, `1.4`): Directory inputs, truncated config pill paths, SHA-1 diagnostics, folder navigator entries, backup filenames, and diagnostic path values.

### Named Rules
**The Tabular Identifier Rule.** Apply `font-variant-numeric: tabular-nums` on progress readouts, metadata counters, file-size chips, and version status lines so numeric columns never jitter as rows update.
**The Compact Scale Rule.** Keep page and drawer headings at `1.25rem` and `1.125rem` respectively so the mod manifest row list claims maximum vertical real estate.

## Layout

The application opens into a `1024×768` desktop window (`main.go`) containing a centered flex-column `.app-shell` (`max-width: 1120px`, `min-height: 100vh`, `padding: 16px 20px`, `gap: 12px`).

1. **Top Command Bar (`.topbar`):** Full-width sheet pairing the `28×28` brand mark and interactive `.config-pill` target/folder summary on the left with grouped `.workflow-group` (`Scan`, `Check Updates`, `Update`, contextual `Cancel`) and `.utility-group` (`Backups (N)`, `Diagnostics`) triggers separated by a `1px × 22px` vertical divider on the right.
2. **Status & Shortcut Strip (`.status-bar`):** Single horizontal `0.75rem` row directly beneath the topbar displaying live `aria-live="polite"` status text on the left and platform-aware keyboard hints (`/ search · ⌘S/Ctrl+S save · Esc close`) on the right.
3. **Full-Width Workbench (`.workbench`):** Expands to fill remaining height (`flex: 1; min-height: 0`), stacking optional `.banner-stack` alerts/progress/confirmations above a sticky `.workbench-toolbar` (`220px` search input + status filter pills + count metadata) and the scrollable `.manifest-list` (`max-height: clamp(320px, calc(100vh - 210px), 620px)`).
4. **Slide-Over Drawers (`.drawer-backdrop` + `.drawer-panel`):** Right-aligned `min(460px, 100vw)` modal drawers house `Settings` (with two-column `1.3fr 1fr` target version + loader `.field-group` and inline OS config-root folder browser), `Backed-up mods`, and `System Diagnostics`.

- **Spacing Rhythm:** Built on a 4px progression (`4px`, `8px`, `12px`, `16px`, `20px`, `24px`) with `12px` inter-section gaps and `10px 16px` manifest row padding for high density.
- **Responsive Breakpoints:**
  - `max-width: 820px`: Reduces `.app-shell` padding to `12px` and switches `.list-item` from 3 columns (`minmax(0, 1.35fr) minmax(0, 1.3fr) auto`) to 2 columns (`minmax(0, 1fr) auto`) with `.mod-status-col` wrapping across `1 / -1`.
  - `max-width: 560px`: Collapses `.field-group` to `1fr`, hides `.divider-v`, expands `.list-search` to `100%`, and wraps workflow/utility button groups full-width.

## Elevation & Depth

Mod Updater uses **flat tonal layering and `1px` structural hairline borders** at rest. Depth is conveyed through contrast between the cool `#f3f4f6` canvas, crisp `#ffffff` panel sheets, and `#f9fafb` inset wells rather than box shadows. Lateral elevation appears exclusively when a slide-over drawer opens above the translucent backdrop (`rgba(17, 24, 39, 0.34)`).

### Shadow Vocabulary
- **Drawer Elevation** (`box-shadow: -8px 0 28px rgba(17, 24, 39, 0.12)`): Applied exclusively to `.drawer-panel` (`z-index: 40`) to separate slide-over settings, backups, and diagnostics from the underlying workbench.
- **Pointer Focus Halo** (`box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.14)`): Applied to `input:focus:not(:focus-visible)` and `select:focus:not(:focus-visible)` alongside a cobalt border shift; keyboard navigation uses a `2px solid` cobalt outline (`outline-offset: 2px`).

### Named Rules
**The Flat Sheet Rule.** Resting cards, notice banners, toolbars, and manifest rows use `1px` `#e5e7eb` hairline borders on flat `#ffffff` or `#f9fafb` fills—never ambient drop shadows.

## Shapes

The geometry pairs clean rounded rectangles with flush interior list dividers across a 4-step radius scale:

- **Small (`6px`):** Nested containers inside recessed wells (`.dep-chip`, `.folder-list`).
- **Medium (`8px`):** Interactive controls (`button`, `input`, `select`, `.config-pill`, `.brand-icon`), notice banners (`.notice-card`, `.preflight-confirm`, `.inline-progress`, `.updates`), `.backup-list`, and `.folder-browser`.
- **Large (`12px`):** Primary structural containers (`.topbar`, `.workbench`).
- **Pill (`999px`):** Status filter pills (`.filter-pill`), file-size chips (`.chip`), drawer header badges (`.dirty-badge`, `.save-badge`), `.action-badge`, `.folder-mods-badge`, `.progress-bar`, and `6px`-wide scrollbars.
- **Flush Dividers:** List entries (`.list-item`, `.backup-list li`, `.folder-entry`, `.diag-item`) have `0px` corner radius and `1px solid` bottom hairline borders (`#e5e7eb`), omitted on `:last-child`.

## Components

Controls share compact `7px 12px` padding, `0.875rem` semi-bold labels, `0.14s ease` state transitions, `2px solid` cobalt `:focus-visible` outlines (`outline-offset: 2px`), and `0.5` disabled opacity. Motion and transitions disable automatically under `@media (prefers-reduced-motion: reduce)`.

### Buttons
- **Shape:** Gently rounded rectangle (`8px` radius).
- **Primary:** Solid cobalt fill (`cobalt-primary`), white text, `7px 12px` padding; darkens to `cobalt-hover` on hover. Used for the single active workflow step (`Scan`, `Check Updates`, or `Update`), `Install Dependencies`, `Confirm Update`, and dirty Settings `Save`.
- **Secondary:** Ice cobalt tint (`cobalt-tint`) with `1px solid rgba(37, 99, 235, 0.28)` border and deep cobalt ink (`cobalt-deep-ink`); shifts to `cobalt-tint-hover` on hover. Used on `Check Updates` after a scan completes to nudge the next step before updating.
- **Ghost / Danger:** Ghost uses white fill (`sheet-white`), `1px` hairline border (`hairline-border`), and `slate-ink` text, shifting to `surface-subtle` and `#d1d5db` border on hover. Danger uses `crimson-surface` with `rgba(185, 28, 28, 0.25)` border and `crimson-status` ink for canceling active operations. Compact utility actions apply `.small-btn` (`4px 8px`, `0.75rem`).

### Chips & Badges
- **Style:** Pill-shaped (`999px` radius) `0.75rem` tags (`tabular-nums`). `.chip` displays file sizes on `surface-subtle` with a `1px` hairline border; `.filter-pill` uses `4px 8px` padding on `surface-subtle`.
- **State:** Active `.filter-pill` flips to solid `slate-ink` (`#111827`) with white text (`aria-pressed="true"`). Drawer and action badges use semantic surface/ink pairs (`amber-surface`/`amber-status` for `Unsaved changes` and backups; `emerald-surface`/`emerald-status` for `Saved` and restorations; `cobalt-tint-hover`/`cobalt-deep-ink` for updated/installed deps).

### Cards / Containers
- **Corner Style:** `12px` radius for primary `.topbar` and `.workbench` sheets; `8px` radius for nested `.notice-card`, `.preflight-confirm`, `.inline-progress`, and `.updates` banners.
- **Background:** `sheet-white` for primary containers; semantic tints (`amber-surface`, `cobalt-tint`, `crimson-surface`) for warning, missing-dependency, and error notices; `surface-subtle` for inline progress and update logs.
- **Shadow Strategy:** Flat at rest (`box-shadow: none`); `.drawer-panel` alone carries `-8px 0 28px rgba(17, 24, 39, 0.12)`.
- **Border:** `1px solid` hairline (`#e5e7eb`) on neutral sheets, or `0.24`–`0.28` alpha semantic borders on notice and preflight cards.
- **Internal Padding:** `12px 16px` on `.topbar`, `.workbench-toolbar`, `.notice-card`, `.preflight-confirm`, and `.updates`; `16px 20px` on drawer headers and bodies.

### Inputs / Fields
- **Style:** `sheet-white` fill, `1px solid` `input-border` (`#d1d5db`), `8px` radius, `7px 12px` padding (`5px 12px` for `.list-search` on `surface-subtle`). `<select>` hides native appearance and embeds a `15px` downward chevron SVG at `right 10px`.
- **Focus:** `2px solid` cobalt `:focus-visible` outline (`outline-offset: 2px`), `cobalt-primary` border shift, and `0 0 0 3px rgba(37, 99, 235, 0.14)` halo on pointer focus.
- **Error / Disabled:** `aria-invalid="true"` shifts border to `crimson-status` paired with a `0.75rem` bold crimson `<p role="alert">`. Checkbox `.toggle` uses `accent-color: #2563eb`.

### Navigation
- **Top Command Bar & Config Pill:** `.topbar` houses the `.brand-mark` (`28×28` cobalt rounded tile with inline 4-tile grid+plus SVG) and `.config-pill` (`surface-subtle`, `8px` radius, optional `7px` amber warning dot, target version/loader label, truncated monospace path, and `Settings` trigger).
- **Slide-Over Drawers & OS Folder Browser:** `.drawer-panel` enters from the right over `190ms cubic-bezier(0.16, 1, 0.3, 1)`. Inside Settings, `.folder-browser` provides OS shortcut pills, current path indicator with `.jar files` badge, live subfolder filter, scrollable `.folder-list` with `mods` auto-badges, and footer pickers.

### Mod Manifest Row & Preflight Confirmation
The signature workbench pattern pairs a 3-column `.list-item` grid (`minmax(0, 1.35fr) minmax(0, 1.3fr) auto`)—showing `.jar` filename + Modrinth match on the left, color-coded compatibility/post-action status + collapsible `SHA-1 diagnostic` `<details>` in the center, and file-size `.chip` on the right—with an inline `.preflight-confirm` strip (`cobalt-tint`) summarizing exact update, compat-fix, backup, dependency, and conflict counts before writing to disk.

## Do's and Don'ts

### Do:
- **Do** dedicate the full `.workbench` width to the mod manifest and tuck Settings, Backups, and Diagnostics into slide-over `.drawer-panel` sheets (`min(460px, 100vw)`).
- **Do** highlight only the next logical workflow action (`Scan`, `Check Updates`, or `Update`) as `.primary` cobalt (`#2563eb`).
- **Do** convey depth with `#ffffff` sheets over `#f3f4f6` ground and `1px` `#e5e7eb` hairline borders, reserving shadows for `.drawer-panel`.
- **Do** enforce `font-variant-numeric: tabular-nums` and `--font-mono` on paths, SHA-1 hashes, sizes, counts, and version numbers.
- **Do** support keyboard workflows (`/`, `⌘S`/`Ctrl+S`, `Esc`), `:focus-visible` `2px` cobalt outlines, and `@media (prefers-reduced-motion: reduce)`.

### Don't:
- **Don't** restore a permanent two-column split layout or mimic all-in-one game launcher sidebars and chrome.
- **Don't** add box shadows to resting cards, notice banners, buttons, or manifest rows.
- **Don't** use semantic emerald (`#047857`), amber (`#b45309`), or crimson (`#b91c1c`) outside compatibility states, preflight warnings, conflict alerts, or active cancel actions.
- **Don't** omit preflight visibility or confirm-before-update summaries before mutating files in the player's `mods` folder.
