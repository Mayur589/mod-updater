package main

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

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

	return scanModsDir(cfg.ModsDir)
}

// ResolveMods scans the mods directory and resolves Modrinth matches by hash.
func (a *App) ResolveMods() (ScanResult, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return ScanResult{}, err
	}

	result, err := scanModsDir(cfg.ModsDir)
	if err != nil {
		return ScanResult{}, err
	}

	if a.modrinth == nil {
		a.modrinth = NewModrinthClient()
	}

	for i := range result.Mods {
		mod := &result.Mods[i]

		version, err := a.modrinth.VersionByHash(mod.Sha1)
		if err != nil {
			if errors.Is(err, ErrModrinthNotFound) {
				mod.Error = "Not found on Modrinth"
				continue
			}
			result.Errors = append(result.Errors, mod.FileName+": "+err.Error())
			continue
		}

		mod.Match = &ModrinthMatch{
			ProjectID:     version.ProjectID,
			VersionID:     version.ID,
			Name:          version.Name,
			VersionNumber: version.VersionNumber,
			GameVersions:  version.GameVersions,
			Loaders:       version.Loaders,
		}

		if cfg.TargetVersion == "" {
			continue
		}

		latest, err := a.modrinth.LatestCompatibleVersion(version.ProjectID, cfg.TargetVersion, cfg.Loader)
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
			IsUpdate:      latest.ID != version.ID,
		}
	}

	return result, nil
}

func scanModsDir(modsDir string) (ScanResult, error) {
	if strings.TrimSpace(modsDir) == "" {
		return ScanResult{}, errors.New("mods directory is not set")
	}

	entries, err := os.ReadDir(modsDir)
	if err != nil {
		return ScanResult{}, err
	}

	result := ScanResult{
		Mods:   make([]ModEntry, 0),
		Errors: make([]string, 0),
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.ToLower(filepath.Ext(name)) != ".jar" {
			continue
		}

		fullPath := filepath.Join(modsDir, name)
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
