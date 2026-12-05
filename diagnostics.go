package main

import "runtime"

// GetDiagnostics returns environment and config details for debugging.
func (a *App) GetDiagnostics() (Diagnostics, error) {
	configPath, err := configFilePath()
	if err != nil {
		configPath = ""
	}

	diag := Diagnostics{
		ConfigPath:    configPath,
		ConfigRootDir: DefaultConfigRootDir(),
		GoOS:          runtime.GOOS,
		GoArch:        runtime.GOARCH,
		BackupMods:    []ModEntry{},
	}

	cfg, err := LoadConfig()
	if err != nil {
		// Return environment and config path even when config.json cannot be parsed.
		return diag, nil
	}

	diag.ModsDir = cfg.ModsDir
	diag.BackupDir = cfg.BackupDir
	diag.TargetVersion = cfg.TargetVersion
	diag.Loader = cfg.Loader
	diag.AutoRestore = cfg.AutoRestore
	backups := listBackupMods(cfg)
	diag.BackupMods = backups
	diag.BackupCount = len(backups)
	return diag, nil
}
