package main

import "github.com/wailsapp/wails/v2/pkg/runtime"

// SelectDirectory opens a native folder picker dialog.
func (a *App) SelectDirectory(title string, defaultDir string) (string, error) {
	if a == nil || a.ctx == nil {
		return "", nil
	}

	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: defaultDir,
	})
}
