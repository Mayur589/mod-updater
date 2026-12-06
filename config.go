package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

const (
	configDirName  = "mod-updater"
	configFileName = "config.json"
)

var validTargetVersionPattern = regexp.MustCompile(`(?i)^(\d+\.\d+(?:\.\d+)?(?:-(?:pre|rc)\d+)?|\d{2}w\d{2}[a-z])$`)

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

func resolveBackupDir(modsDir string, backupDir string) string {
	cleanMods := trimDirPath(modsDir)
	cleanBackup := trimDirPath(backupDir)
	if cleanBackup != "" {
		return cleanBackup
	}
	return defaultBackupDir(cleanMods)
}

func trimDirPath(dir string) string {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return ""
	}
	return strings.TrimRight(trimmed, `/\`)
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
	return normalizeConfig(AppConfig{
		ModsDir:       DefaultMinecraftModsDir(),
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

	cfg = normalizeConfigWithFallback(cfg)

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}

// ValidateConfig normalizes cfg and checks path relationships and target version formatting.
func ValidateConfig(cfg AppConfig) ConfigValidation {
	normalized := normalizeConfig(cfg)
	mods := trimDirPath(normalized.ModsDir)
	backup := trimDirPath(normalized.BackupDir)

	out := ConfigValidation{
		Normalized:     normalized,
		BackupNoteKind: "note",
	}

	if mods != "" && backup != "" {
		if mods == backup {
			out.BackupMatchesMods = true
			out.BackupNote = "Backup folder matches Mods folder — incompatible mods would remain in mods."
			out.BackupNoteKind = "warning"
		} else if !(strings.HasPrefix(backup, mods+"/") || strings.HasPrefix(backup, mods+`\`)) {
			out.BackupOutsideMods = true
			out.BackupNote = "Backup folder is outside the selected Mods folder."
			out.BackupNoteKind = "note"
		}
	}

	if normalized.TargetVersion != "" && !validTargetVersionPattern.MatchString(normalized.TargetVersion) {
		out.TargetVersionWarning = "Expected a Minecraft version like 26.3 or 1.21.4."
	}

	return out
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

func normalizeConfigWithFallback(cfg AppConfig) AppConfig {
	cfg = normalizeConfig(cfg)
	if cfg.ModsDir == "" {
		cfg.ModsDir = DefaultMinecraftModsDir()
		cfg = normalizeConfig(cfg)
	}
	return cfg
}

// BrowseDirectories lists subdirectories and quick shortcuts starting from dir
// (or the OS application config root when dir is empty or unavailable).
func (a *App) BrowseDirectories(dir string) (DirectoryListing, error) {
	return browseDirectory(dir)
}

// ValidateConfig evaluates path and version warnings for unsaved configuration values.
func (a *App) ValidateConfig(cfg AppConfig) ConfigValidation {
	return ValidateConfig(cfg)
}

func browseDirectory(dir string) (DirectoryListing, error) {
	homeDir, _ := os.UserHomeDir()
	configRoot := DefaultConfigRootDir()
	target := resolveExistingDirectory(dir, configRoot, homeDir)
	if target == "" {
		return DirectoryListing{}, errors.New("unable to resolve a readable folder")
	}

	entries, err := os.ReadDir(target)
	if err != nil {
		return DirectoryListing{}, err
	}

	folders := make([]DirectoryShortcut, 0)
	hasJarFiles := false
	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(target, name)
		isDir := entry.IsDir()
		if !isDir && entry.Type()&os.ModeSymlink != 0 {
			if info, statErr := os.Stat(fullPath); statErr == nil && info.IsDir() {
				isDir = true
			}
		}

		if isDir {
			folders = append(folders, DirectoryShortcut{
				Label: name,
				Path:  fullPath,
			})
			continue
		}

		if strings.ToLower(filepath.Ext(name)) == ".jar" {
			hasJarFiles = true
		}
	}

	sort.Slice(folders, func(i, j int) bool {
		iMods := strings.EqualFold(folders[i].Label, "mods")
		jMods := strings.EqualFold(folders[j].Label, "mods")
		if iMods != jMods {
			return iMods
		}
		li := strings.ToLower(folders[i].Label)
		lj := strings.ToLower(folders[j].Label)
		if li != lj {
			return li < lj
		}
		return folders[i].Label < folders[j].Label
	})

	parent := filepath.Dir(target)
	if parent == target {
		parent = ""
	}

	return DirectoryListing{
		CurrentPath: target,
		ParentPath:  parent,
		Folders:     folders,
		Shortcuts:   buildDirectoryShortcuts(configRoot, homeDir),
		HasJarFiles: hasJarFiles,
	}, nil
}

func buildDirectoryShortcuts(configRoot string, homeDir string) []DirectoryShortcut {
	candidates := []DirectoryShortcut{
		{Label: "Config Folder", Path: configRoot},
		{Label: "Minecraft", Path: DefaultMinecraftRootDir()},
		{Label: "Home", Path: homeDir},
	}

	shortcuts := make([]DirectoryShortcut, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		clean := strings.TrimSpace(candidate.Path)
		if clean == "" {
			continue
		}
		clean = filepath.Clean(clean)
		if _, exists := seen[clean]; exists {
			continue
		}
		info, err := os.Stat(clean)
		if err != nil || !info.IsDir() {
			continue
		}
		seen[clean] = struct{}{}
		shortcuts = append(shortcuts, DirectoryShortcut{
			Label: candidate.Label,
			Path:  clean,
		})
	}
	return shortcuts
}
