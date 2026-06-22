package main

import "runtime"

// GetDiagnostics returns environment and config details for debugging.
func (a *App) GetDiagnostics() (Diagnostics, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return Diagnostics{}, err
	}

	configPath, err := configFilePath()
	if err != nil {
		configPath = ""
	}

	return Diagnostics{
		ConfigPath:    configPath,
		GoOS:          runtime.GOOS,
		GoArch:        runtime.GOARCH,
		ModsDir:       cfg.ModsDir,
		BackupDir:     cfg.BackupDir,
		TargetVersion: cfg.TargetVersion,
		Loader:        cfg.Loader,
		AutoRestore:   cfg.AutoRestore,
	}, nil
}
