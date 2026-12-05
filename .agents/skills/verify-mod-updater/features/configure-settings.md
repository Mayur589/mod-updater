# Configure settings

Configure settings lets a user enter or pick the mods folder, backup folder, target Minecraft version, mod loader, and auto-restore preference, save them to disk, and confirm the persisted values in Diagnostics.

## Sub-features

- `config-defaults` loads starter defaults (`Loader: fabric`, `AutoRestore: true`, platform default mods path) when no `config.json` exists.
- `config-save` trims and writes edited fields to `config.json` (`0600`).
- `config-diagnostics` refreshes the Diagnostics panel with the saved config path, OS/arch, and stored settings.

## How to get to it (user POV)

- Edit `Mods folder`, `Backup folder`, `Target Minecraft version`, `Loader`, or `Auto-restore when a compatible version exists` in the `Settings` panel and click `Save`.
- Click `Choose mods folder` or `Choose backup folder` to open the native OS folder picker (interactive desktop only).
- Click `Refresh` in the `Diagnostics` panel to reload config and environment info.

## Driving it with control-mod-updater.mjs

Preconditions:

- `launch --run-dir "$RUN_DIR"` and `doctor --run-dir "$RUN_DIR"` succeeded.
- No `config.json` exists yet inside `"$RUN_DIR/home/Library/Application Support/mod-updater/"`.

- **Capture initial defaults.** Run `control-mod-updater.mjs snapshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/configure-settings/01-initial.json"`. Status reads `Config loaded.` and `Diagnostics` shows `Loader` = `fabric` and `Auto-restore` = `On`.
- **Edit settings fields.** Run `control-mod-updater.mjs fill --run-dir "$RUN_DIR" --label "Mods folder" --value "$RUN_DIR/mods"`, `control-mod-updater.mjs fill --run-dir "$RUN_DIR" --label "Backup folder" --value "$RUN_DIR/backup"`, `control-mod-updater.mjs fill --run-dir "$RUN_DIR" --label "Target Minecraft version" --value "1.21.1"`, `control-mod-updater.mjs fill --run-dir "$RUN_DIR" --label "Loader" --value "forge"`, and `control-mod-updater.mjs toggle --run-dir "$RUN_DIR" --label "Auto-restore backed-up mods" --checked false`.
- **Save config.** Click `Save` (`control-mod-updater.mjs click --run-dir "$RUN_DIR" --name "Save"`) and wait (`control-mod-updater.mjs wait-status --run-dir "$RUN_DIR" --contains "Config saved."`).
- **Confirm Diagnostics & disk persistence.** Open `System Diagnostics` (click `.diagnostics-summary`), click `Refresh` (`control-mod-updater.mjs click --run-dir "$RUN_DIR" --name "Refresh"`), capture UI proof (`control-mod-updater.mjs snapshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/configure-settings/02-saved.json"` and `control-mod-updater.mjs screenshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/configure-settings/saved.png"`), and inspect `"$RUN_DIR/home/Library/Application Support/mod-updater/config.json"`. Both `System Diagnostics` and `config.json` match the saved `Config file` path and platform.

## Gotchas

- `Scan`, `Resolve`, and `Update` read `config.json` from disk (`LoadConfig()`), not unsaved form inputs; always click `Save` before running them.
- `SaveConfig` does not return the normalized config back to the React form inputs; check `Diagnostics` or `config.json` for post-save normalized defaults (for example, when `Backup folder` was left blank).
- `Choose mods folder` and `Choose backup folder` open a native OS directory dialog (`dialog.go`) that cannot be driven inside headless Chromium.
