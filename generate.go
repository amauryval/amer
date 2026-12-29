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
