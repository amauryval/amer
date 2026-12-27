// Package amer is the Amer module hosted by the platform. It stores and serves nothing yet.
package amer

import (
	"context"

	"github.com/MyAppLibs/go-pkg/database"
	"github.com/MyAppLibs/go-pkg/starter"
	"github.com/go-chi/chi/v5"
)

// Name is the module's route prefix, database file and schema name.
const Name = "amer"

// App is the amer module.
type App struct{}

// New creates the module.
func New() *App {
	return &App{}
}

// Name returns "amer", the module's route prefix and database name.
func (a *App) Name() string {
	return Name
}

// Schemas returns the module's one schema, without migration as long as it has no table.
func (a *App) Schemas() []database.Schema {
	return []database.Schema{{Name: Name}}
}

// Open keeps nothing of the host: the module has no store yet.
func (a *App) Open(context.Context, starter.Host) error {
	return nil
}

// RegisterRoutes mounts nothing: the module has no route yet.
func (a *App) RegisterRoutes(chi.Router) {}

// Erasures returns none: the module holds no data yet.
func (a *App) Erasures() []starter.Erasure {
	return nil
}

// BeforeRestore allows every restore: the module has no work in progress.
func (a *App) BeforeRestore(context.Context) error {
	return nil
}

// AfterRestore has nothing to resume.
func (a *App) AfterRestore(context.Context, bool) {}

// Close has nothing to stop.
func (a *App) Close() error {
	return nil
}
