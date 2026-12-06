package main

import (
	"context"
	"errors"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx      context.Context
	sync     *ModSync
	opMu     sync.Mutex
	opCancel context.CancelFunc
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

func (a *App) beginOperation() (context.Context, func(), error) {
	a.opMu.Lock()
	defer a.opMu.Unlock()

	if a.opCancel != nil {
		return nil, nil, errors.New("another operation is already in progress")
	}

	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	opCtx, cancel := context.WithCancel(parent)
	a.opCancel = cancel

	done := func() {
		a.opMu.Lock()
		if a.opCancel != nil {
			a.opCancel = nil
		}
		a.opMu.Unlock()
		cancel()
	}
	return opCtx, done, nil
}

// CancelOperation cancels an active resolve or update operation.
func (a *App) CancelOperation() {
	a.opMu.Lock()
	cancel := a.opCancel
	a.opMu.Unlock()

	if cancel != nil {
		cancel()
	}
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

	res, err := a.sync.Scan(cfg.ModsDir)
	if err != nil {
		return ScanResult{}, err
	}
	backups := listBackupMods(cfg)
	res.BackupMods = backups
	res.BackupCount = len(backups)
	return res, nil
}

// ResolveMods scans the mods directory and resolves Modrinth matches by hash.
func (a *App) ResolveMods() (ScanResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return ScanResult{}, err
	}

	opCtx, finish, err := a.beginOperation()
	if err != nil {
		return ScanResult{}, err
	}
	defer finish()

	res, err := a.sync.ResolveProgress(opCtx, cfg, a.emitUpdateProgress)
	if err != nil {
		return res, err
	}
	backups := listBackupMods(cfg)
	res.BackupMods = backups
	res.BackupCount = len(backups)
	return res, nil
}

// UpdateMods resolves Modrinth versions and updates or backs up mods for the target version.
func (a *App) UpdateMods() (UpdateResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return UpdateResult{}, err
	}

	opCtx, finish, err := a.beginOperation()
	if err != nil {
		return UpdateResult{}, err
	}
	defer finish()

	return a.sync.UpdateContext(opCtx, cfg, a.emitUpdateProgress)
}

// InstallDependencies downloads any missing required dependencies for the current mods.
func (a *App) InstallDependencies() (UpdateResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return UpdateResult{}, err
	}

	opCtx, finish, err := a.beginOperation()
	if err != nil {
		return UpdateResult{}, err
	}
	defer finish()

	return a.sync.InstallMissingDependencies(opCtx, cfg, a.emitUpdateProgress)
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
