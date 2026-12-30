package amer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/amauryval/amer/internal/analysis"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

// listeners tells each of them what a commit changed.
type listeners []store.Listener

func (l listeners) Written(tables map[string]bool) {
	for _, listener := range l {
		listener.Written(tables)
	}
}

func (l listeners) Changed(tables []string) {
	for _, listener := range l {
		listener.Changed(tables)
	}
}

// duckDir is where the work directory keeps the extension of DuckDB and what it spills.
const duckDir = "duckdb"

// openFiles opens the contents and what reads the data files among them, which opens nothing before
// the first reading; closing releases both.
func (a *App) openFiles() (*files.Dir, *datafile.Reader, func() error, error) {
	contents, err := files.Open(a.options.WorkDir)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open the files: %w", err)
	}
	reader := datafile.New(filepath.Join(a.options.WorkDir, duckDir), contents, a.diskRoom().Take,
		a.options.Logger)
	return contents, reader, func() error { return errors.Join(reader.Close(), contents.Close()) }, nil
}

// openAnalyses answers the questions of the project from now on; closing gives them up.
func (a *App) openAnalyses(storage *store.Store, reader *datafile.Reader) (func() error, error) {
	analyzer, err := analysis.New(filepath.Join(a.options.WorkDir, duckDir), storage, reader, a.options.Logger)
	if err != nil {
		return nil, fmt.Errorf("open the analyses: %w", err)
	}
	a.analyzer.Store(analyzer)
	return analyzer.Close, nil
}

// openStorage opens the storage and what makes its tiles; closing releases both, the tiles first.
func (a *App) openStorage(ctx context.Context, hub *realtime.Hub,
	beforeFiles func(context.Context, func(context.Context, string) error) (func() error, error),
) (*store.Store, *tiles.Maker, func() error, error) {
	maker := tiles.New(filepath.Join(a.options.WorkDir, duckDir), a.options.Logger)
	// The tiles are told first: who the hub tells of a write then asks for what is current.
	storage, err := a.open(ctx, a.options.WorkDir, listeners{maker, hub}, beforeFiles)
	if err != nil {
		return nil, nil, nil, errors.Join(err, maker.Close())
	}
	return storage, maker, func() error { return errors.Join(maker.Close(), storage.Close()) }, nil
}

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
