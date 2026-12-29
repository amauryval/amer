package amer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// GenerateTypeScript writes to w the TypeScript client of the tables: those the project's migrations
// make when some are given, else those in the database of the work directory, which is only read,
// whether or not an instance runs on it.
func (a *App) GenerateTypeScript(ctx context.Context, w io.Writer) error {
	current, added, err := a.readContract(ctx)
	if err != nil {
		return err
	}
	_, err = w.Write(gen.TypeScript(current, added))
	return err
}

// GenerateVersionTypeScript is GenerateTypeScript for a version of an API: v1 of the main one, shop
// the current one of a named API, shop/v1 one of its versions.
func (a *App) GenerateVersionTypeScript(ctx context.Context, w io.Writer, ref string) error {
	current, added, err := a.readContract(ctx)
	if err != nil {
		return err
	}
	api, version, known := schema.ParseRef(ref)
	var contract *schema.Schema
	if known {
		contract, known = current.Contract(api, version)
	}
	if !known {
		return fmt.Errorf("no API or version %q", ref)
	}
	_, err = w.Write(gen.VersionTypeScript(contract, ref, added))
	return err
}

func (a *App) readContract(ctx context.Context) (*schema.Schema, gen.Added, error) {
	if err := api.CheckBasePath(a.options.BasePath); err != nil {
		return nil, gen.Added{}, err
	}
	if err := a.start(); err != nil {
		return nil, gen.Added{}, err
	}
	current, err := a.contractSchema(ctx)
	return current, gen.Added{Addressed: a.addressedFunctions(), Channels: a.channels,
		BasePath: a.options.BasePath}, err
}

// contractSchema is the schema the migrations of the project make, or that of the database.
func (a *App) contractSchema(ctx context.Context) (*schema.Schema, error) {
	migrated, err := a.migrations().Any()
	switch {
	case err != nil:
		return nil, err
	case migrated:
		return a.migratedSchema(ctx)
	}
	current, err := store.ReadSchema(ctx, a.options.WorkDir)
	if errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("%w; migrations may be given instead", err)
	}
	return current, err
}

// migratedSchema applies the files of the project to a database made for this alone, writing none.
func (a *App) migratedSchema(ctx context.Context) (read *schema.Schema, err error) {
	dir, err := os.MkdirTemp("", "amer-gen-")
	if err != nil {
		return nil, fmt.Errorf("make a directory for the migrations: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	options := a.storeOptions(dir)
	options.Migrations.Writer = nil
	options.Logger = slog.New(slog.DiscardHandler)
	storage, err := store.Open(ctx, options)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, storage.Close()) }()
	current, _ := storage.Current()
	return current, nil
}

func (a *App) addressedFunctions() []string {
	var names []string
	for name, function := range a.functions {
		if function.Path != "" {
			names = append(names, name)
		}
	}
	return names
}
