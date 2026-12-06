---
version: 1
slug: "frontend-src-app-jsx"
primary_target: "frontend/src/App.jsx"
related_targets: []
---

# Surface Brief: Mod Updater (`frontend/src/App.jsx`)

- **Mode:** Operate (solo Minecraft players upgrading an existing `mods` folder in `1024×768` desktop window)
- **Scope:** Full-width workbench redesign replacing the permanent two-column split, tucking Settings (`Mods folder` + OS config-root folder browser, `Backup folder`, target version, loader, auto-restore), Backed-up mods, and System Diagnostics into focused drawers, while surfacing inter-mod conflicts and missing dependency downloads inline.

## Direction contract

THESIS: Give the player's modlist the full `1024×768` workbench so updates, compatibility switches, missing dependencies, and conflicts scan cleanly without permanent settings clutter, refusing the old two-column split card layout.

OWN-WORLD: Standalone crisp desktop utility palette (`#F3F4F6` cool neutral ground, `#FFFFFF` elevated sheet surface with `1px` structural hairline borders, `#111827` primary ink, `#4B5563` secondary ink, `#2563EB` primary cobalt action accent, `#B45309` compatibility/warning amber, `#047857` up-to-date green, `#B91C1C` conflict/error crimson) paired with system sans typography, tabular numeric version tags, and zero-fluff controls.

STORY: On opening, the player immediately sees their active target (`Minecraft <version> · <Loader>`) and `Mods` folder summary in a single top command bar, uses the OS config-root folder browser inside a slide-over Settings drawer if needed, clicks `Scan` -> `Check Updates` -> `Install Dependencies` / `Update`, and reviews pairwise conflicts or backed-up mods before touching disk.

FIRST VIEWPORT: Top command bar (`header.topbar`) with title `Mod Updater`, interactive target+folder summary button opening the Settings drawer, primary workflow button strip (`Scan`, `Check Updates`, `Update`), and subtle `Backups (N)` / `Diagnostics` triggers; directly below sits a full-width scannable workbench (`section.workbench`) with search (`/`), status filter pills (`All`, `Updates`, `Compat Fixes`, `Conflicts`, `Backup`, `Up to date`), guardrail/dependency action strip when applicable, and high-density mod rows filling the remaining height cleanly.

FORM: Canon standalone desktop utility (`Standard Desktop Launcher Panel` — category convention executed at full craft, adapted away from all-in-one game launchers), position 1 (canon); seed:b79be20c1aadaec2

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
