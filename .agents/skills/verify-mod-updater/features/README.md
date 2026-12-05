# mod-updater verification map

This directory is the maintained source for verifying the user-facing behavior of `mod-updater`. Read this index before driving the app, then follow the matching feature file.

## Baseline preconditions

- Launch an isolated instance with `.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs launch --run-dir "$RUN_DIR"`.
- Ensure port `5173` is free before launch so Vite does not collide with another `wails dev` session.
- Run `.agents/skills/verify-mod-updater/scripts/control-mod-updater.mjs doctor --run-dir "$RUN_DIR"` and require `httpReady: true` and `wailsBindingsReady: true`.
- Never drive a `mod-updater` window or `wails dev` process that was not started by the current verification run.

## Driving conventions

- Start every recipe from a clean `$RUN_DIR` unless testing persistence across actions in the same run.
- Prefer visible form labels (`Mods folder`, `Backup folder`, `Target Minecraft version`, `Loader`) and button text (`Save`, `Scan`, `Resolve`, `Update`, `Refresh`).
- Treat every command as literal. Quote all paths and labels.
- Verify disk side effects (`config.json`, `mods/`, `backup/`) alongside the UI `snapshot` and `screenshot`.
- Always run `cleanup` when done, and never delete `"$RUN_DIR/evidence/"`.

## Proof and skip reporting

- Capture the action and the resulting state, not only the final screen.
- UI proof includes a JSON DOM snapshot (`snapshot --out ...`) and a PNG screenshot (`screenshot --out ...`) with the `Mod Updater` heading and status card visible.
- Disk proof includes reading the persisted `config.json` or listing `.jar` files in `$RUN_DIR/mods` and `$RUN_DIR/backup`.
- Report an unreachable path with the attempted command and unmet precondition (for example, offline environment when testing Modrinth resolution). Do not weaken a recipe to make it pass.

## Feature entry contract

Each feature file starts with an H1 title and one summary paragraph, followed by four H2 sections in order:

1. `Sub-features`
2. `How to get to it (user POV)`
3. `Driving it with control-mod-updater.mjs` (starting with `Preconditions:`)
4. `Gotchas`

## Features

- [Configure settings](./configure-settings.md) covers editing paths/version/loader/auto-restore, saving `config.json`, and verifying Diagnostics.
- [Scan mods](./scan-mods.md) covers scanning local `.jar` files, SHA-1 computation, size chips, and missing-folder errors.
- [Resolve Modrinth matches](./resolve-modrinth.md) covers hash lookups, version match metadata, update/up-to-date badges, and unknown mod errors.
- [Update and backup mods](./update-and-backup.md) covers updating compatible mods, backing up unsupported mods, live progress updates, and auto-restoring from backup.
