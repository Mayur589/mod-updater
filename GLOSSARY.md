# Domain Glossary

Shared vocabulary for `mod-updater`.

- **Mod (`ModEntry`)**: A local `.jar` file in the active mods folder or backup folder, identified by path, filename, size, and SHA-1 hash.
- **Mod Catalog (`ModCatalog`)**: The external mod repository seam used to look up versions by SHA-1 hash, find compatible versions for a target Minecraft release and loader, and download replacement `.jar` files. Currently backed by `ModrinthClient`.
- **Mod Sync (`ModSync`)**: The core module that inventories local `.jar` files, resolves current and compatible versions through `ModCatalog`, and applies updates, downgrades, backups, and restores.
- **Backup (`BackupDir`)**: The staging directory (defaulting to `.mod-updater-backup` inside `ModsDir`) where incompatible mods are moved during sync and from which they can be restored when `AutoRestore` is enabled.
- **Target Configuration (`AppConfig`)**: User-configured paths (`ModsDir`, `BackupDir`), target Minecraft version, mod `Loader` (`fabric` or `forge`), and `AutoRestore` preference.
