package amer

import (
	"context"
	"fmt"
	"io"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// GenerateTypeScript writes to w the TypeScript client of the tables in the database of the work
// directory, which is only read, whether or not an instance runs on it.
func (a *App) GenerateTypeScript(ctx context.Context, w io.Writer) error {
	current, added, err := a.readContract(ctx)
	if err != nil {
		return err
	}
	_, err = w.Write(gen.TypeScript(current, added))
	return err
}

// GenerateVersionTypeScript is GenerateTypeScript for a version of the API, named as v1 is.
func (a *App) GenerateVersionTypeScript(ctx context.Context, w io.Writer, version string) error {
	current, added, err := a.readContract(ctx)
	if err != nil {
		return err
	}
	contract, known := current.Contract(version)
	if !known {
		return fmt.Errorf("no version %q of the API", version)
	}
	_, err = w.Write(gen.VersionTypeScript(contract, version, added))
	return err
}

func (a *App) readContract(ctx context.Context) (*schema.Schema, gen.Added, error) {
	if err := api.CheckBasePath(a.options.BasePath); err != nil {
		return nil, gen.Added{}, err
	}
	if err := a.start(); err != nil {
		return nil, gen.Added{}, err
	}
	current, err := store.ReadSchema(ctx, a.options.WorkDir)
	return current, gen.Added{Addressed: a.addressedFunctions(), Channels: a.channels,
		BasePath: a.options.BasePath}, err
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
