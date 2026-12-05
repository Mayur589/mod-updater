package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// SelectDirectory opens a native folder picker dialog starting from an existing directory
// or the OS application config root.
func (a *App) SelectDirectory(title string, defaultDir string) (string, error) {
	if a == nil || a.ctx == nil {
		return "", nil
	}

	homeDir, _ := os.UserHomeDir()
	resolvedDefault := resolveExistingDirectory(defaultDir, DefaultConfigRootDir(), homeDir)

	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: resolvedDefault,
		ShowHiddenFiles:  true,
	})
}

// BrowseDirectories lists subdirectories and quick shortcuts starting from dir
// (or the OS application config root when dir is empty or unavailable).
func (a *App) BrowseDirectories(dir string) (DirectoryListing, error) {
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

	shortcuts := buildDirectoryShortcuts(configRoot, homeDir)
	return DirectoryListing{
		CurrentPath: target,
		ParentPath:  parent,
		Folders:     folders,
		Shortcuts:   shortcuts,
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
