package main

import (
	"context"
)

// App struct
type App struct {
	ctx      context.Context
	modrinth *ModrinthClient
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		modrinth: NewModrinthClient(),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}
