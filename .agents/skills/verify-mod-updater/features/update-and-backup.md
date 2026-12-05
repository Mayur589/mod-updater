# Update and backup mods

Update and backup mods resolves installed `.jar` files against the target Minecraft release and loader, replaces outdated mods with downloaded files, moves unsupported mods to `Backup folder`, emits live `update:progress` updates, and restores backed-up mods when `Auto-restore` is enabled.

## Sub-features

- `update-replace` downloads the primary `.jar` for compatible updates/downgrades and removes the prior file.
- `update-backup` moves mods with no compatible target version into `BackupDir`.
- `update-restore` restores previously backed-up mods into `ModsDir` when `AutoRestore` is enabled and a compatible version exists.
- `update-progress` streams `update:progress` events to the status card progress bar across both main and backup items.

## How to get to it (user POV)

- Save `Mods folder`, `Backup folder`, `Target Minecraft version`, `Loader`, and `Auto-restore when a compatible version exists`, then click `Update` in `Scan Results`.

## Driving it with control-mod-updater.mjs

Preconditions:

- `launch --run-dir "$RUN_DIR"` and `doctor --run-dir "$RUN_DIR"` succeeded.
- Network access to `https://api.modrinth.com/v2` and Modrinth CDN is available.
- `"$RUN_DIR/mods"` and/or `"$RUN_DIR/backup"` contain authentic Modrinth `.jar` fixtures matching the test scenarios (`updated`/`downgraded`/`up_to_date`/`backed_up`/`restored`/`skipped`).

- **Save target config.** Fill `Mods folder`, `Backup folder`, `Target Minecraft version`, and `Loader`, set `Auto-restore when a compatible version exists`, click `Save`, and `wait-status --contains "Config saved."`.
- **Run Update.** Click `Update` (`control-mod-updater.mjs click --run-dir "$RUN_DIR" --name "Update"`) and wait (`control-mod-updater.mjs wait-status --run-dir "$RUN_DIR" --contains "Update finished."` with `--timeout 60000`).
- **Capture proof & verify disk.** Run `control-mod-updater.mjs snapshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/update-and-backup/updated.json"` and `control-mod-updater.mjs screenshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/update-and-backup/updated.png"`. Verify `actions` in `Update results` and check `"$RUN_DIR/mods"` and `"$RUN_DIR/backup"` on disk to confirm updated jars replaced old files, unsupported jars moved to `backup/`, restored jars returned to `mods/`, and no `.tmp` files remain.

## Gotchas

- `Target Minecraft version` is required; clicking `Update` when blank sets status `Update failed. Check target version and paths.`.
- `Update` mutates files in `$RUN_DIR/mods` and `$RUN_DIR/backup`, but `App.jsx` does not automatically re-run `Scan` afterward; click `Scan` if you need the upper mod list refreshed.
- Requires live Modrinth network access and real `.jar` hashes; report unmet preconditions if offline or missing fixtures.
