package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	configDirName  = "mod-updater"
	configFileName = "config.json"
)

func configFilePath() (string, error) {
	configRoot, err := os.UserConfigDir()
	if err != nil || configRoot == "" {
		return "", errors.New("unable to resolve user config directory")
	}

	return filepath.Join(configRoot, configDirName, configFileName), nil
}

func defaultBackupDir(modsDir string) string {
	if modsDir == "" {
		return ""
	}
	return filepath.Join(modsDir, ".mod-updater-backup")
}

// DefaultConfigRootDir returns the main per-OS application config directory.
func DefaultConfigRootDir() string {
	if configRoot, err := os.UserConfigDir(); err == nil && strings.TrimSpace(configRoot) != "" {
		return configRoot
	}
	homeDir, _ := os.UserHomeDir()
	return homeDir
}

// DefaultMinecraftRootDir returns the platform default Minecraft folder, if it can be resolved.
func DefaultMinecraftRootDir() string {
	modsDir := DefaultMinecraftModsDir()
	if modsDir == "" {
		return ""
	}
	return filepath.Dir(modsDir)
}

func resolveExistingDirectory(candidates ...string) string {
	for _, raw := range candidates {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		dir := filepath.Clean(trimmed)
		for {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return ""
}

// DefaultMinecraftModsDir returns the platform default mods folder, if it can be resolved.
func DefaultMinecraftModsDir() string {
	homeDir, _ := os.UserHomeDir()

	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return ""
		}
		return filepath.Join(appData, ".minecraft", "mods")
	case "darwin":
		if homeDir == "" {
			return ""
		}
		return filepath.Join(homeDir, "Library", "Application Support", "minecraft", "mods")
	default:
		if homeDir == "" {
			return ""
		}
		return filepath.Join(homeDir, ".minecraft", "mods")
	}
}

// DefaultConfig builds a starter config with sane defaults.
func DefaultConfig() AppConfig {
	modsDir := DefaultMinecraftModsDir()

	return normalizeConfig(AppConfig{
		ModsDir:       modsDir,
		BackupDir:     defaultBackupDir(modsDir),
		TargetVersion: "",
		Loader:        LoaderFabric,
		AutoRestore:   true,
	})
}

// LoadConfig reads the config file or returns defaults if it does not exist.
func LoadConfig() (AppConfig, error) {
	path, err := configFilePath()
	if err != nil {
		return AppConfig{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return AppConfig{}, err
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return AppConfig{}, err
	}

	return normalizeConfig(cfg), nil
}

// SaveConfig persists the config to disk.
func SaveConfig(cfg AppConfig) error {
	path, err := configFilePath()
	if err != nil {
		return err
	}

	cfg = normalizeConfig(cfg)
	if cfg.ModsDir == "" {
		cfg.ModsDir = DefaultMinecraftModsDir()
		if cfg.BackupDir == "" {
			cfg.BackupDir = defaultBackupDir(cfg.ModsDir)
		}
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}

func normalizeConfig(cfg AppConfig) AppConfig {
	cfg.ModsDir = strings.TrimSpace(cfg.ModsDir)
	cfg.BackupDir = strings.TrimSpace(cfg.BackupDir)
	cfg.TargetVersion = strings.TrimSpace(cfg.TargetVersion)

	if cfg.Loader == "" {
		cfg.Loader = LoaderFabric
	}

	if cfg.ModsDir != "" && cfg.BackupDir == "" {
		cfg.BackupDir = defaultBackupDir(cfg.ModsDir)
	}

	return cfg
}
