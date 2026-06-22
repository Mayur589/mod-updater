package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// UpdateMods resolves Modrinth versions and updates or backs up mods for the target version.
func (a *App) UpdateMods() (UpdateResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return UpdateResult{}, err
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

	result := UpdateResult{
		Actions: make([]UpdateAction, 0),
		Errors:  make([]string, 0),
	}

	modsResult, err := scanModsDir(cfg.ModsDir)
	if err != nil {
		return UpdateResult{}, err
	}

	if len(modsResult.Mods) == 0 {
		a.emitUpdateProgress(0, 0, "No mods found to update")
		return result, nil
	}

	if a.modrinth == nil {
		a.modrinth = NewModrinthClient()
	}

	total := len(modsResult.Mods)
	for index, mod := range modsResult.Mods {
		action := UpdateAction{FileName: mod.FileName}
		a.emitUpdateProgress(index+1, total, "Processing "+mod.FileName)
		version, err := a.modrinth.VersionByHash(mod.Sha1)
		if err != nil {
			if errors.Is(err, ErrModrinthNotFound) {
				action.Action = "skipped"
				action.Message = "Not found on Modrinth"
				result.Actions = append(result.Actions, action)
				continue
			}
			result.Errors = append(result.Errors, mod.FileName+": "+err.Error())
			continue
		}

		latest, err := a.modrinth.LatestCompatibleVersion(version.ProjectID, cfg.TargetVersion, cfg.Loader)
		if err != nil {
			result.Errors = append(result.Errors, mod.FileName+": "+err.Error())
			continue
		}

		if latest == nil {
			if err := moveToBackup(mod, cfg.BackupDir); err != nil {
				result.Errors = append(result.Errors, mod.FileName+": "+err.Error())
				continue
			}
			action.Action = "backed_up"
			action.FromVersion = version.VersionNumber
			action.Message = "No compatible version, moved to backup"
			result.Actions = append(result.Actions, action)
			continue
		}

		if latest.ID == version.ID {
			action.Action = "up_to_date"
			action.FromVersion = version.VersionNumber
			action.ToVersion = latest.VersionNumber
			action.Message = "Already compatible"
			result.Actions = append(result.Actions, action)
			continue
		}

		file, err := selectDownloadFile(*latest)
		if err != nil {
			result.Errors = append(result.Errors, mod.FileName+": "+err.Error())
			continue
		}

		targetPath := filepath.Join(cfg.ModsDir, file.Filename)
		if err := downloadAndReplace(a.modrinth, file.URL, targetPath, mod.Path); err != nil {
			result.Errors = append(result.Errors, mod.FileName+": "+err.Error())
			continue
		}

		if latest.DatePublished.Before(version.DatePublished) {
			action.Action = "downgraded"
			action.Message = "Downgraded to target version"
		} else {
			action.Action = "updated"
			action.Message = "Updated to latest compatible"
		}
		action.FromVersion = version.VersionNumber
		action.ToVersion = latest.VersionNumber
		result.Actions = append(result.Actions, action)
	}

	if cfg.AutoRestore {
		restoreActions, restoreErrors := restoreFromBackup(cfg, a.modrinth)
		result.Actions = append(result.Actions, restoreActions...)
		result.Errors = append(result.Errors, restoreErrors...)
	}

	a.emitUpdateProgress(total, total, "Update complete")

	return result, nil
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

func restoreFromBackup(cfg AppConfig, client *ModrinthClient) ([]UpdateAction, []string) {
	actions := make([]UpdateAction, 0)
	errorsOut := make([]string, 0)

	entries, err := os.ReadDir(cfg.BackupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return actions, errorsOut
		}
		errorsOut = append(errorsOut, "backup: "+err.Error())
		return actions, errorsOut
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.ToLower(filepath.Ext(entry.Name())) != ".jar" {
			continue
		}

		path := filepath.Join(cfg.BackupDir, entry.Name())
		hash, err := hashFileSHA1(path)
		if err != nil {
			errorsOut = append(errorsOut, entry.Name()+": "+err.Error())
			continue
		}

		version, err := client.VersionByHash(hash)
		if err != nil {
			if errors.Is(err, ErrModrinthNotFound) {
				actions = append(actions, UpdateAction{
					FileName: entry.Name(),
					Action:   "skipped",
					Message:  "Backup not on Modrinth",
				})
				continue
			}
			errorsOut = append(errorsOut, entry.Name()+": "+err.Error())
			continue
		}

		latest, err := client.LatestCompatibleVersion(version.ProjectID, cfg.TargetVersion, cfg.Loader)
		if err != nil {
			errorsOut = append(errorsOut, entry.Name()+": "+err.Error())
			continue
		}
		if latest == nil {
			continue
		}

		file, err := selectDownloadFile(*latest)
		if err != nil {
			errorsOut = append(errorsOut, entry.Name()+": "+err.Error())
			continue
		}

		targetPath := filepath.Join(cfg.ModsDir, file.Filename)
		if err := downloadAndReplace(client, file.URL, targetPath, ""); err != nil {
			errorsOut = append(errorsOut, entry.Name()+": "+err.Error())
			continue
		}

		if err := os.Remove(path); err != nil {
			errorsOut = append(errorsOut, entry.Name()+": "+err.Error())
			continue
		}

		actions = append(actions, UpdateAction{
			FileName:    entry.Name(),
			Action:      "restored",
			FromVersion: version.VersionNumber,
			ToVersion:   latest.VersionNumber,
			Message:     "Restored to mods folder",
		})
	}

	return actions, errorsOut
}

func moveToBackup(mod ModEntry, backupDir string) error {
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return err
	}

	targetPath := filepath.Join(backupDir, mod.FileName)
	return os.Rename(mod.Path, targetPath)
}

func downloadAndReplace(client *ModrinthClient, url string, targetPath string, existingPath string) error {
	tmpPath := targetPath + ".tmp"
	if err := client.downloadFile(url, tmpPath); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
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
