# Mod Updater

Mod Updater is a desktop app built with Wails and React for managing Minecraft mods from Modrinth. It scans a mods folder, matches `.jar` files against Modrinth by SHA-1 hash, checks for a compatible version for a target Minecraft release, and updates or backs up mods as needed.

## What It Does

- Scans a Minecraft `mods` folder for `.jar` files.
- Computes SHA-1 hashes and looks up the matching Modrinth version.
- Checks the latest compatible version for a target Minecraft version and loader.
- Downloads replacement files from Modrinth.
- Moves incompatible mods to a backup folder.
- Optionally restores backed up mods when a compatible version appears again.
- Shows diagnostics for the current config and runtime environment.

## Project Layout

- Go backend: `main.go`, `app.go`, `scan.go`, `update.go`, `modrinth.go`, `config.go`, `diagnostics.go`, `dialog.go`, `types.go`
- React frontend: `frontend/src/App.jsx`
- Wails config: `wails.json`
- Release workflow: `.github/workflows/release.yml`

## Requirements

- Go 1.23 or newer
- Node.js 20 or newer
- Wails CLI `v2`
- On Linux, the native GTK/WebKit build packages required by Wails

Suggested Linux packages:

```bash
sudo apt-get update
sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.0-dev build-essential pkg-config
```

## Build From Scratch

1. Clone the repository.
2. Install the Wails CLI:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
```

3. Install frontend dependencies:

```bash
cd frontend
npm install
```

4. Build or run the app from the project root:

```bash
wails dev
```

To create a production build:

```bash
wails build
```

## How It Works

The app stores its config in your user config directory under `mod-updater/config.json`. On first launch it tries to prefill the default Minecraft mods folder for your platform:

- Windows: `%APPDATA%\.minecraft\mods`
- macOS: `~/Library/Application Support/minecraft/mods`
- Linux: `~/.minecraft/mods`

Inside the app you can set:

- Mods folder
- Backup folder
- Target Minecraft version
- Loader: Fabric or Forge
- Auto-restore behavior

## Typical Workflow

1. Open the app.
2. Set your mods folder and backup folder if needed.
3. Save the config.
4. Run Scan to list local mods.
5. Run Resolve to match mods against Modrinth.
6. Run Update to download compatible versions or move unsupported mods to backup.

## Release Builds

GitHub Actions can build release artifacts for all three operating systems.

- Linux: `mod-updater-linux-amd64.tar.gz`
- Windows: `mod-updater-windows-amd64.zip`
- macOS: `mod-updater-macos-universal.zip`

Push a tag that starts with `v` to generate a GitHub Release automatically, for example `v1.0.0`.

## Notes

- The macOS release is built as a universal binary, so it runs on both Intel and Apple Silicon Macs.
- If you change the frontend or Go code, rebuild with `wails build` before packaging a release.
