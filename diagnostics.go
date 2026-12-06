package main

import "runtime"

// GetDiagnostics returns runtime environment and config file info for debugging.
func (a *App) GetDiagnostics() (Diagnostics, error) {
	configPath, err := configFilePath()
	if err != nil {
		configPath = ""
	}

	return Diagnostics{
		ConfigPath:    configPath,
		ConfigRootDir: DefaultConfigRootDir(),
		GoOS:          runtime.GOOS,
		GoArch:        runtime.GOARCH,
	}, nil
}
