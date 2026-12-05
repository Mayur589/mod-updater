---
name: verify-mod-updater
description: "Verify mod-updater's Wails v2 desktop app and React UI end-to-end using an isolated wails dev instance and headless Chromium CDP. Use when proving config persistence, folder scanning, Modrinth resolution, or mod update/backup/restore behavior."
---

# Verify mod-updater

Drive the real `mod-updater` Wails v2 + React desktop app against an isolated `HOME` and disposable `mods`/`backup` directories, using the feature map in [features/README.md](./features/README.md).

## Isolation & Surface

- **Primary surface:** Wails v2 desktop app (`main.go`, `app.go`) serving the React UI (`frontend/src/App.jsx`) with live Go IPC bindings (`window.go.main.App.*`) and `update:progress` events.
- **State isolation:** `config.go` stores settings at `$HOME/Library/Application Support/mod-updater/config.json` (via `os.UserConfigDir()`). The helper isolates `HOME=<run-dir>/home` while preserving `GOPATH`, `GOCACHE`, `GOMODCACHE`, and `npm_config_cache`, and binds `wails dev` to a free ephemeral `-devserver` port.
- **Concurrency limit:** `wails dev` launches Vite on `localhost:5173`. Two `wails dev` instances cannot run concurrently; `launch` aborts if port `5173` is already listening. Never drive an existing user-launched instance.

## Launch

Run the helper from the repository root with a unique run directory:

```bash
RUN_DIR="/tmp/mod-updater-verify-$(date +%s)-$$"
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs launch --run-dir "$RUN_DIR"
```

- Starts `wails dev -devserver 127.0.0.1:<port> -noreload -nogorebuild -nocolour` in a new process group with isolated `HOME="$RUN_DIR/home"` and disposable `"$RUN_DIR/mods"` and `"$RUN_DIR/backup"` directories.
- Waits for `To develop in the browser... navigate to: http://127.0.0.1:<port>` in `wails.log`, verifies `GET /` with `Accept: text/html` returns `200` with `<script src="/wails/ipc.js">` and `<title>Mod Updater</title>`, launches headless Helium (`/Applications/Helium.app/Contents/MacOS/Helium`, overridable via `MOD_UPDATER_BROWSER`), and waits until `.status-text` advances past `"Ready to scan."` (meaning `GetConfig()` resolved).

## Doctor

Run before driving any feature or whenever anything looks wrong:

```bash
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs doctor --run-dir "$RUN_DIR"
```

Read-only check verifying `wailsPid` and `browserPid` are alive, `GET /` (`Accept: text/html`) returns Wails-injected HTML, `window.go.main.App.GetConfig` is bound, and the `Mod Updater` heading is rendered.

## Drive

Follow a recipe in [features/](./features/README.md) using the real labels and button names from `frontend/src/App.jsx`:

- **Text/select inputs:** `--label "Mods folder"`, `"Backup folder"`, `"Target Minecraft version"`, `"Loader"` (`fabric` or `forge`)
- **Checkbox:** `--label "Auto-restore backed-up mods when compatible versions appear"`
- **Buttons:** `--name "Save"`, `"Scan"`, `"Check Updates"`, `"Update"`, `"Refresh"`, `"Discard"`, `"Cancel"`
- **Native folder buttons (OS dialog):** `"Browse"` (`aria-label="Choose mods folder"` and `"Choose backup folder"`) invoke `runtime.OpenDirectoryDialog` (`dialog.go`) and cannot be driven headlessly; type paths directly into the `"Mods folder"` and `"Backup folder"` inputs instead.

Example action + wait sequence:

```bash
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs fill --run-dir "$RUN_DIR" --label "Mods folder" --value "$RUN_DIR/mods"
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs click --run-dir "$RUN_DIR" --name "Save"
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs wait-status --run-dir "$RUN_DIR" --contains "Config saved."
```

## Evidence

Store all proof artifacts under `"$RUN_DIR/evidence/<feature>/"` so cleanup retains them:

- Capture the action and resulting state, not only the final screen (`snapshot` before/after or per step + `screenshot` PNG).
- Verify on-disk side effects alongside visible UI state (`config.json` contents at `"$RUN_DIR/home/Library/Application Support/mod-updater/config.json"`, `.jar` files in `"$RUN_DIR/mods"` and `"$RUN_DIR/backup"`).
- Never use internal Go/JS setters or bypasses to fake UI results. Note that `Resolve` and `Update` call live `https://api.modrinth.com/v2` (`modrinth.go`), so those journeys require network access and real Modrinth `.jar` fixtures (or report the unmet precondition).

```bash
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs snapshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/<feature>/state.json"
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs screenshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/<feature>/screen.png"
```

## Cleanup

Always run cleanup after finishing (including after failed runs). It kills only the tracked `browserPid` and `wailsPid` process groups from `state.json`, removes `home/`, `helium-profile/`, `mods/`, `backup/`, `state.json`, and logs, and **retains** `"$RUN_DIR/evidence/"`:

```bash
.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs cleanup --run-dir "$RUN_DIR"
```

## Helpers

Executable script: [scripts/control-mod-updater.mjs](./scripts/control-mod-updater.mjs) (requires Node.js with built-in `WebSocket` and `fetch`, Wails CLI `v2.12.0`, and Helium or another Chromium binary in `MOD_UPDATER_BROWSER`).

Subcommands:
- `launch --run-dir <dir> [--port <port>] [--evidence-dir <dir>]`
- `doctor --run-dir <dir>`
- `fill --run-dir <dir> (--label <text> | --id <id>) --value <val>`
- `toggle --run-dir <dir> --label <text> [--checked true|false]`
- `click --run-dir <dir> --name <buttonText>`
- `wait-status --run-dir <dir> --contains <text> [--timeout <ms>]`
- `snapshot --run-dir <dir> [--out <file>]`
- `screenshot --run-dir <dir> --out <pngPath>`
- `cleanup --run-dir <dir>`
