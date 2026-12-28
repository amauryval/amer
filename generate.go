package amer

import (
	"context"
	"io"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/store"
)

// GenerateTypeScript writes to w the TypeScript client of the tables in the database of the work
// directory, which is only read, whether or not an instance runs on it.
func (a *App) GenerateTypeScript(ctx context.Context, w io.Writer) error {
	if err := a.start(); err != nil {
		return err
	}
	current, err := store.ReadSchema(ctx, a.options.WorkDir)
	if err != nil {
		return err
	}
	_, err = w.Write(gen.TypeScript(current,
		gen.Added{Addressed: a.addressedFunctions(), Channels: a.channels}))
	return err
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
