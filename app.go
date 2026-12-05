package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx  context.Context
	sync *ModSync
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		sync: NewModSync(NewModrinthClient()),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetConfig exposes the current app configuration to the frontend.
func (a *App) GetConfig() (AppConfig, error) {
	return LoadConfig()
}

// SaveConfig persists user changes to disk.
func (a *App) SaveConfig(cfg AppConfig) error {
	return SaveConfig(cfg)
}

// ScanMods reads the mods folder and returns file metadata and hashes.
func (a *App) ScanMods() (ScanResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return ScanResult{}, err
	}

	return a.sync.Scan(cfg.ModsDir)
}

// ResolveMods scans the mods directory and resolves Modrinth matches by hash.
func (a *App) ResolveMods() (ScanResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return ScanResult{}, err
	}

	return a.sync.Resolve(cfg)
}

// UpdateMods resolves Modrinth versions and updates or backs up mods for the target version.
func (a *App) UpdateMods() (UpdateResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return UpdateResult{}, err
	}

	return a.sync.Update(cfg, a.emitUpdateProgress)
}

func (a *App) emitUpdateProgress(current int, total int, message string) {
	if a == nil || a.ctx == nil {
		return
	}

	runtime.EventsEmit(a.ctx, "update:progress", UpdateProgress{
		Current: current,
		Total:   total,
		Message: message,
	})
}
