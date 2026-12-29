package amer

import (
	"context"
	"database/sql"
	"os"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/store"
)

// Write runs fn in one transaction and returns once committed. It returns ErrClosed while the
// instance is not running, and must not be called from within fn or a before hook. With the context
// of a request, it asks who calls when the project has hooks: write before answering, as for CallerOf.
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

func (a *App) storeOptions(dir string) store.Options {
	return store.Options{
		Dir:    dir,
		Series: a.series,
		Hooks:  a.hooks,
		Logger: a.options.Logger,
		// Never named by the rules of a table.
		AdminRole:  auth.AdminRoleOf(a.options.Auth),
		Migrations: a.migrations(),
	}
}

func (a *App) migrations() store.Migrations {
	if directory := a.options.WriteMigrations; directory != "" {
		return store.Migrations{Files: os.DirFS(directory), Writer: disk.Dir(directory)}
	}
	return store.Migrations{Files: a.options.Migrations}
}

func (a *App) open(ctx context.Context, dir string, listener store.Listener,
	beforeFiles func(context.Context, func(context.Context, string) error) (func() error, error),
) (*store.Store, error) {
	options := a.storeOptions(dir)
	// The real time signals leave from the storage.
	options.Listener, options.BeforeFiles = listener, beforeFiles
	return store.Open(ctx, options)
}
