package main

import (
	"os"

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
