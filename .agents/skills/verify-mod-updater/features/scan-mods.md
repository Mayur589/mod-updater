# Scan mods

Scan mods reads the configured mods folder, filters `.jar` files (ignoring non-jar files and subdirectories), computes SHA-1 hashes and file sizes, and renders each mod entry or scan failure.

## Sub-features

- `scan-jars` lists `.jar` files in `ModsDir` with filename, SHA-1 hex digest, and MB size chip.
- `scan-filter` ignores subdirectories and non-`.jar` files.
- `scan-missing-dir` reports a failure status when `ModsDir` does not exist.

## How to get to it (user POV)

- Configure and save `Mods folder` in `Settings`, then click `Scan` in the `Scan Results` panel.

## Driving it with control-mod-updater.mjs

Preconditions:

- `launch --run-dir "$RUN_DIR"` and `doctor --run-dir "$RUN_DIR"` succeeded.
- `"$RUN_DIR/mods"` contains fixture `.jar` files (e.g. `sodium-test.jar`) plus an ignored file (`notes.txt`) and subdirectory (`ignored.jar/`).

- **Configure mods folder.** Run `control-mod-updater.mjs fill --run-dir "$RUN_DIR" --label "Mods folder" --value "$RUN_DIR/mods"`, `control-mod-updater.mjs click --run-dir "$RUN_DIR" --name "Save"`, and `control-mod-updater.mjs wait-status --run-dir "$RUN_DIR" --contains "Config saved."`.
- **Trigger scan.** Click `Scan` (`control-mod-updater.mjs click --run-dir "$RUN_DIR" --name "Scan"`) and wait (`control-mod-updater.mjs wait-status --run-dir "$RUN_DIR" --contains "Scan complete:"`).
- **Verify UI & SHA-1.** Capture snapshot (`control-mod-updater.mjs snapshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/scan-mods/01-scanned.json"`) and screenshot (`control-mod-updater.mjs screenshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/scan-mods/scanned.png"`). Confirm `meta` shows `1 mod` and `0 errors`, `mods[0].title` equals `sodium-test.jar`, and `SHA1 <digest>` matches `shasum -a 1 "$RUN_DIR/mods/sodium-test.jar"`.
- **Verify missing-folder handling.** Point `Mods folder` to `"$RUN_DIR/missing-mods"`, click `Save`, wait for `"Config saved."`, click `Scan`, and run `control-mod-updater.mjs wait-status --run-dir "$RUN_DIR" --contains "Scan failed."`. Capture `control-mod-updater.mjs snapshot --run-dir "$RUN_DIR" --out "$RUN_DIR/evidence/scan-mods/02-missing-dir.json"`.

## Gotchas

- `Scan` checks the saved `ModsDir` in `config.json`, not an unsaved input value.
- Subdirectories whose names end in `.jar` are skipped (`entry.IsDir()`), while broken symlinks ending in `.jar` surface in `Scan errors`.
