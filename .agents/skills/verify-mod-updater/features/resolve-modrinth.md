# Resolve Modrinth matches

Resolve Modrinth matches hashes `.jar` files in `ModsDir`, queries Modrinth by SHA-1 to identify each mod project and current version, and checks whether a compatible version exists for the saved `Target Minecraft version` and `Loader`.

## Sub-features

- `resolve-match` populates Modrinth `versionNumber` and `name` for recognized `.jar` hashes.
- `resolve-target` marks `Update available -> <version>` or `Up to date for target version` when `TargetVersion` is saved.
- `resolve-unknown` marks unrecognized `.jar` files inline with `Not found on Modrinth` without aborting the batch.

## How to get to it (user POV)

- Save `Mods folder`, `Target Minecraft version`, and `Loader` in `Settings`, then click `Resolve` in the `Scan Results` panel.

## Driving it with control-mod-updater.mjs

Preconditions:

- `launch --run-dir "$RUN_DIR"` and `doctor --run-dir "$RUN_DIR"` succeeded.
- Network access to `https://api.modrinth.com/v2` is available, and `"$RUN_DIR/mods"` contains at least one authentic Modrinth `.jar` (plus an optional synthetic `unknown.jar`).

- **Configure target and mods folder.** Fill `Mods folder` (`"$RUN_DIR/mods"`), `Target Minecraft version` (for example `"1.21.1"`), and `Loader` (`"fabric"`), click `Save`, and `wait-status --contains "Config saved."`.
- **Run Check Updates.** Click `Check Updates` (`control-mod-updater.mjs click --run-dir "$RUN_DIR" --name "Check Updates"`) and wait (`control-mod-updater.mjs wait-status --run-dir "$RUN_DIR" --contains "Compatibility check complete:"` with `--timeout 30000`).
- **Capture proof.** Run `control-mod-updater.mjs snapshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/resolve-modrinth/resolved.json"` and `control-mod-updater.mjs screenshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/resolve-modrinth/resolved.png"`. Confirm matched rows show `Modrinth <version> · <name>`, target status (`Update available` or `Up to date`), incompatible mods show `moves to backup on Update`, and synthetic jars show `Not on Modrinth — skipped on Update`.

## Gotchas

- `modrinth.go` hardcodes `https://api.modrinth.com/v2`; offline environments cannot pass this journey and must report the network/fixture unmet precondition rather than mocking the backend.
- `Resolve` sets `isUpdate: latest.ID != current.ID`, so a compatible version with an older `date_published` still displays `Update available -> ...` in the scan list even though `Update` will classify it as `downgraded`.
- `VersionByHash` is rate-limited at 1 request per 300ms, so large mod folders need a higher `--timeout` on `wait-status`.
