package amer

import (
	"context"
	"database/sql"
	"slices"

	"github.com/amauryval/amer/internal/store"
)

// Migrate applies the missing migrations and closes, without serving.
func (a *App) Migrate(ctx context.Context) error {
	if err := a.start(); err != nil {
		return err
	}
	storage, err := a.open(ctx, a.options.WorkDir)
	if err != nil {
		return err
	}
	return storage.Close()
}

// Write runs fn in one transaction and returns once committed. It returns ErrClosed while the
// instance is not running, and must not be called from within fn or a before hook.
func (a *App) Write(ctx context.Context, fn func(*Tx) error) error {
	storage := a.storage.Load()
	if storage == nil {
		return ErrClosed
	}
	return storage.Write(ctx, fn)
}

// Query reads on the read-only pool; the caller closes the rows.
// It returns ErrClosed while the instance is not running.
func (a *App) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	storage := a.storage.Load()
	if storage == nil {
		return nil, ErrClosed
	}
	return storage.Query(ctx, query, args...)
}

func (a *App) open(ctx context.Context, dir string) (*store.Store, error) {
	project := store.Series{Files: a.options.Migrations}
	return store.Open(ctx, store.Options{
		Dir:           dir,
		Series:        append(slices.Clone(a.series), project),
		MigrationsDir: a.options.MigrationsDir,
		Hooks:         a.hooks,
		Logger:        a.options.Logger,
	})
}
