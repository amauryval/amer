package amer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/amauryval/amer/internal/gen"
)

// GenerateTypeScript writes to w the TypeScript client of the tables the migrations make, applied to
// a database thrown away after: neither the work directory nor the project is written.
func (a *App) GenerateTypeScript(ctx context.Context, w io.Writer) (err error) {
	if err := a.start(); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "amer-gen-*")
	if err != nil {
		return fmt.Errorf("create a temporary directory: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	storage, err := a.open(ctx, dir)
	if err != nil {
		return err
	}
	current, _ := storage.Current()
	types := gen.TypeScript(current)
	if err := storage.Close(); err != nil {
		return err
	}
	_, err = w.Write(types)
	return err
}
