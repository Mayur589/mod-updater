package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ModCatalog abstracts remote version lookups and file downloads for ModSync.
type ModCatalog interface {
	VersionByHash(hash string) (*modrinthVersion, error)
	LatestCompatibleVersion(projectID, gameVersion string, loader Loader) (*modrinthVersion, error)
	downloadFile(url string, destPath string) error
}

// ProgressFunc receives incremental progress updates during a sync run.
type ProgressFunc func(current, total int, message string)

// ModSync consolidates local mod inventory, remote version resolution, and file updates/backups.
type ModSync struct {
	catalog ModCatalog
}

// NewModSync constructs a ModSync backed by the given catalog.
func NewModSync(catalog ModCatalog) *ModSync {
	return &ModSync{catalog: catalog}
}

// Scan reads the mods folder and returns file metadata and SHA-1 hashes.
func (s *ModSync) Scan(modsDir string) (ScanResult, error) {
	return scanModsDir(modsDir, false)
}

// Resolve scans the mods folder and resolves current and compatible target versions.
func (s *ModSync) Resolve(cfg AppConfig) (ScanResult, error) {
	return s.ResolveProgress(context.Background(), cfg, nil)
}

// ResolveContext scans the mods folder and resolves versions until completion or ctx cancellation.
func (s *ModSync) ResolveContext(ctx context.Context, cfg AppConfig) (ScanResult, error) {
	return s.ResolveProgress(ctx, cfg, nil)
}

// ResolveProgress scans the mods folder and emits per-mod progress while resolving versions.
func (s *ModSync) ResolveProgress(ctx context.Context, cfg AppConfig, onProgress ProgressFunc) (ScanResult, error) {
	if s.catalog == nil {
		return ScanResult{}, errors.New("mod catalog is not configured")
	}

	result, err := scanModsDir(cfg.ModsDir, false)
	if err != nil {
		return ScanResult{}, err
	}

	total := len(result.Mods)
	if total == 0 {
		emitProgress(onProgress, 0, 0, "No mods found to check")
		return result, nil
	}

	for i := range result.Mods {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, i, total, "Compatibility check canceled")
			return result, err
		}
		mod := &result.Mods[i]
		emitProgress(onProgress, i+1, total, "Checking "+mod.FileName)

		current, latest, notFound, err := s.resolveModVersion(*mod, cfg)
		if notFound {
			mod.Error = "Not found on Modrinth"
			continue
		}
		if current != nil {
			mod.Match = &ModrinthMatch{
				ProjectID:     current.ProjectID,
				VersionID:     current.ID,
				Name:          current.Name,
				VersionNumber: current.VersionNumber,
				GameVersions:  current.GameVersions,
				Loaders:       current.Loaders,
			}
		}
		if err != nil {
			result.Errors = append(result.Errors, mod.FileName+": "+err.Error())
			continue
		}
		if latest == nil {
			continue
		}

		mod.Update = &ModrinthUpdate{
			VersionID:     latest.ID,
			Name:          latest.Name,
			VersionNumber: latest.VersionNumber,
			IsUpdate:      latest.ID != current.ID,
		}
	}

	emitProgress(onProgress, total, total, "Compatibility check complete")
	return result, nil
}

// Update resolves mods against the target config and updates, backs up, or restores .jar files.
func (s *ModSync) Update(cfg AppConfig, onProgress ProgressFunc) (UpdateResult, error) {
	return s.UpdateContext(context.Background(), cfg, onProgress)
}

// UpdateContext resolves and applies mod updates/backups/restores until completion or ctx cancellation.
func (s *ModSync) UpdateContext(ctx context.Context, cfg AppConfig, onProgress ProgressFunc) (UpdateResult, error) {
	if s.catalog == nil {
		return UpdateResult{}, errors.New("mod catalog is not configured")
	}
	if strings.TrimSpace(cfg.TargetVersion) == "" {
		return UpdateResult{}, errors.New("target Minecraft version is required")
	}
	if strings.TrimSpace(cfg.ModsDir) == "" {
		return UpdateResult{}, errors.New("mods directory is not set")
	}
	if cfg.BackupDir == "" {
		cfg.BackupDir = defaultBackupDir(cfg.ModsDir)
	}

	if err := os.MkdirAll(cfg.BackupDir, 0o755); err != nil {
		return UpdateResult{}, err
	}

	modsResult, err := scanModsDir(cfg.ModsDir, false)
	if err != nil {
		return UpdateResult{}, err
	}

	result := UpdateResult{
		Actions: make([]UpdateAction, 0),
		Errors:  append(make([]string, 0, len(modsResult.Errors)), modsResult.Errors...),
	}

	var backupResult ScanResult
	if cfg.AutoRestore {
		var backupErr error
		backupResult, backupErr = scanModsDir(cfg.BackupDir, true)
		if backupErr != nil {
			result.Errors = append(result.Errors, "backup: "+backupErr.Error())
		} else {
			result.Errors = append(result.Errors, backupResult.Errors...)
		}
	}

	total := len(modsResult.Mods) + len(backupResult.Mods)
	if total == 0 {
		emitProgress(onProgress, 0, 0, "No mods found to update")
		return result, nil
	}

	step := 0
	for _, mod := range modsResult.Mods {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, step, total, "Update canceled")
			return result, err
		}
		step++
		emitProgress(onProgress, step, total, "Processing "+mod.FileName)
		action, errMsg := s.applyModUpdate(mod, cfg)
		if action != nil {
			result.Actions = append(result.Actions, *action)
		}
		if errMsg != "" {
			result.Errors = append(result.Errors, errMsg)
		}
	}

	for _, mod := range backupResult.Mods {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, step, total, "Update canceled")
			return result, err
		}
		step++
		emitProgress(onProgress, step, total, "Restoring "+mod.FileName)
		action, errMsg := s.applyBackupRestore(mod, cfg)
		if action != nil {
			result.Actions = append(result.Actions, *action)
		}
		if errMsg != "" {
			result.Errors = append(result.Errors, errMsg)
		}
	}

	emitProgress(onProgress, total, total, "Update complete")
	return result, nil
}

func (s *ModSync) resolveModVersion(mod ModEntry, cfg AppConfig) (current *modrinthVersion, latest *modrinthVersion, notFound bool, err error) {
	current, err = s.catalog.VersionByHash(mod.Sha1)
	if err != nil {
		if errors.Is(err, ErrModrinthNotFound) {
			return nil, nil, true, nil
		}
		return nil, nil, false, err
	}

	if strings.TrimSpace(cfg.TargetVersion) == "" {
		return current, nil, false, nil
	}

	latest, err = s.catalog.LatestCompatibleVersion(current.ProjectID, cfg.TargetVersion, cfg.Loader)
	if err != nil {
		return current, nil, false, err
	}

	return current, latest, false, nil
}

func (s *ModSync) applyModUpdate(mod ModEntry, cfg AppConfig) (*UpdateAction, string) {
	current, latest, notFound, err := s.resolveModVersion(mod, cfg)
	if notFound {
		return &UpdateAction{
			FileName: mod.FileName,
			Action:   "skipped",
			Message:  "Not found on Modrinth",
		}, ""
	}
	if err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	if latest == nil {
		if err := moveToBackup(mod, cfg.BackupDir); err != nil {
			return nil, mod.FileName + ": " + err.Error()
		}
		return &UpdateAction{
			FileName:    mod.FileName,
			Action:      "backed_up",
			FromVersion: current.VersionNumber,
			Message:     "No compatible version, moved to backup",
		}, ""
	}

	if latest.ID == current.ID {
		return &UpdateAction{
			FileName:    mod.FileName,
			Action:      "up_to_date",
			FromVersion: current.VersionNumber,
			ToVersion:   latest.VersionNumber,
			Message:     "Already compatible",
		}, ""
	}

	file, err := selectDownloadFile(*latest)
	if err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	targetPath := filepath.Join(cfg.ModsDir, file.Filename)
	if err := downloadAndReplace(s.catalog, file.URL, targetPath, mod.Path); err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	action := UpdateAction{
		FileName:    mod.FileName,
		FromVersion: current.VersionNumber,
		ToVersion:   latest.VersionNumber,
	}
	if latest.DatePublished.Before(current.DatePublished) {
		action.Action = "downgraded"
		action.Message = "Downgraded to target version"
	} else {
		action.Action = "updated"
		action.Message = "Updated to latest compatible"
	}
	return &action, ""
}

func (s *ModSync) applyBackupRestore(mod ModEntry, cfg AppConfig) (*UpdateAction, string) {
	current, latest, notFound, err := s.resolveModVersion(mod, cfg)
	if notFound {
		return &UpdateAction{
			FileName: mod.FileName,
			Action:   "skipped",
			Message:  "Backup not on Modrinth",
		}, ""
	}
	if err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}
	if latest == nil {
		return nil, ""
	}

	file, err := selectDownloadFile(*latest)
	if err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	targetPath := filepath.Join(cfg.ModsDir, file.Filename)
	if err := downloadAndReplace(s.catalog, file.URL, targetPath, ""); err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	if err := os.Remove(mod.Path); err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	return &UpdateAction{
		FileName:    mod.FileName,
		Action:      "restored",
		FromVersion: current.VersionNumber,
		ToVersion:   latest.VersionNumber,
		Message:     "Restored to mods folder",
	}, ""
}

func emitProgress(fn ProgressFunc, current int, total int, message string) {
	if fn != nil {
		fn(current, total, message)
	}
}

func scanModsDir(dir string, missingOK bool) (ScanResult, error) {
	result := ScanResult{
		Mods:   make([]ModEntry, 0),
		Errors: make([]string, 0),
	}

	if strings.TrimSpace(dir) == "" {
		return ScanResult{}, errors.New("mods directory is not set")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if missingOK && os.IsNotExist(err) {
			return result, nil
		}
		return ScanResult{}, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.ToLower(filepath.Ext(name)) != ".jar" {
			continue
		}

		fullPath := filepath.Join(dir, name)
		info, err := entry.Info()
		if err != nil {
			result.Errors = append(result.Errors, name+": "+err.Error())
			continue
		}

		hash, err := hashFileSHA1(fullPath)
		if err != nil {
			result.Errors = append(result.Errors, name+": "+err.Error())
			continue
		}

		result.Mods = append(result.Mods, ModEntry{
			FileName: name,
			Path:     fullPath,
			Sha1:     hash,
			Size:     info.Size(),
		})
	}

	return result, nil
}

func hashFileSHA1(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha1.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func moveToBackup(mod ModEntry, backupDir string) error {
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return err
	}

	targetPath := filepath.Join(backupDir, mod.FileName)
	return os.Rename(mod.Path, targetPath)
}

func downloadAndReplace(catalog ModCatalog, url string, targetPath string, existingPath string) error {
	tmpPath := targetPath + ".tmp"
	if err := catalog.downloadFile(url, tmpPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if existingPath != "" && existingPath != targetPath {
		if err := os.Remove(existingPath); err != nil {
			return err
		}
	}

	return nil
}

func selectDownloadFile(version modrinthVersion) (modrinthFile, error) {
	if len(version.Files) == 0 {
		return modrinthFile{}, fmt.Errorf("no downloadable files")
	}

	for _, file := range version.Files {
		if file.Primary {
			return file, nil
		}
	}

	return version.Files[0], nil
}

func listBackupMods(cfg AppConfig) []ModEntry {
	dir := cfg.BackupDir
	if dir == "" {
		dir = defaultBackupDir(cfg.ModsDir)
	}
	if strings.TrimSpace(dir) == "" {
		return []ModEntry{}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return []ModEntry{}
	}

	backups := make([]ModEntry, 0)
	for _, entry := range entries {
		if entry.IsDir() || strings.ToLower(filepath.Ext(entry.Name())) != ".jar" {
			continue
		}

		name := entry.Name()
		var size int64
		if info, infoErr := entry.Info(); infoErr == nil {
			size = info.Size()
		}
		backups = append(backups, ModEntry{
			FileName: name,
			Path:     filepath.Join(dir, name),
			Size:     size,
		})
	}
	return backups
}
