# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Solo Minecraft players upgrading an existing modded setup to a newer Minecraft release (using Fabric or Forge).

## Product Purpose

Mod Updater exists to take the manual trial-and-error out of upgrading a Minecraft `mods` folder. Success means a player can scan local `.jar` files, verify Modrinth compatibility for a target Minecraft version and loader, update compatible mods in place, safely move temporarily incompatible mods to a backup folder, and automatically restore them once compatible releases appear.

## Positioning

Direct folder-in-place mod updating with reversible backup and auto-restore—letting players keep their existing Minecraft launcher and setup rather than migrating into an all-in-one launcher.

## Operating Context

- Desktop application built with Wails v2 (Go backend + React frontend) targeting macOS, Windows, and Linux.
- Operates on local filesystem directories: platform-default or user-selected `mods` folder (`%APPDATA%\.minecraft\mods`, `~/Library/Application Support/minecraft/mods`, `~/.minecraft/mods`), backup folder (default `.mod-updater-backup` inside `mods`), and persisted user config (`mod-updater/config.json` in `os.UserConfigDir()`).
- Typical player workflow: configure folders, target Minecraft version, loader, and auto-restore preference; save config; run **Scan**; run **Resolve**; run **Update** with live progress feedback and inspect **Diagnostics** if needed.

## Capabilities and Constraints

- **Confirmed capabilities:**
  - Scan `.jar` files in `ModsDir`, compute SHA-1 hashes and file sizes, and report non-fatal per-file scan errors.
  - Resolve installed `.jar` hashes against Modrinth v2 and check the latest compatible release for `TargetVersion` and `Loader` (`fabric` or `forge`).
  - Update or downgrade mods atomically via `.tmp` download and rename, move incompatible mods to `BackupDir`, and restore backed-up mods when `AutoRestore` is enabled.
  - Native directory picker dialogs (`SelectDirectory`) and a Diagnostics view (`ConfigPath`, `GoOS`/`GoArch`, active settings).
- **Technical constraints:**
  - Cross-platform parity across macOS (`darwin/universal`), Windows (`windows-amd64`), and Linux (`linux-amd64`).
  - Depends on live Modrinth v2 endpoints (`https://api.modrinth.com/v2`) with 10-minute in-memory TTL caching and 300ms hash-lookup throttling.
- **Explicitly undecided:**
  - Whether mod sources beyond Modrinth will ever be added remains undecided.

## Brand Commitments

- Product name: **Mod Updater** (`mod-updater`).
- Existing visual assets: `build/appicon.png`, `build/windows/icon.ico`, and `frontend/src/assets/images/logo-universal.png`.
- Standalone Canon Commitment: Keep Mod Updater as a clean, standalone desktop utility focused directly on browsing/selecting the OS config `mods` folder and managing updates, dependencies, and backups—without mimicking all-in-one game launchers.

## Evidence on Hand

- Working codebase and documentation: `README.md`, `GLOSSARY.md`, `app.go`, `sync.go`, `modrinth.go`, `config.go`, `diagnostics.go`, `dialog.go`, and `frontend/src/App.jsx`.
- Automated unit tests in `sync_test.go` and an end-to-end verification harness in `.agents/skills/verify-mod-updater/`.
- No user testimonials, adoption metrics, or external benchmarks exist; future work must not fabricate them.

## Product Principles

1. **Non-destructive by default:** Never silently lose incompatible mods; stage them in backup and restore them automatically when compatibility returns.
2. **Keep the player's launcher:** Work directly on the player's existing `mods` folder instead of requiring a new launcher or account migration.
3. **Clear pre-flight visibility:** Let players scan local files and inspect Modrinth compatibility before mutating their `mods` directory.
4. **Cross-platform parity:** Settings, paths, dialogs, and builds work consistently across macOS, Windows, and Linux.

## Accessibility & Inclusion

Clean keyboard operability and legible contrast across controls, status messages, and result lists inside the desktop webview; no stricter formal compliance standard established.
