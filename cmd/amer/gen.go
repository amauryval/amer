package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/amauryval/amer"
)

// genTarget is what gen writes: the client of /api, of a named API or of a version, and where.
type genTarget struct {
	api string // "" for /api, else v1, shop or shop/v1
	out string // "" for the standard output
}

// generate writes the TypeScript client to its target once it is whole.
func generate(ctx context.Context, app *amer.App, target genTarget, stdout io.Writer) error {
	var types bytes.Buffer
	write := app.GenerateTypeScript
	if target.api != "" {
		write = func(ctx context.Context, w io.Writer) error {
			return app.GenerateVersionTypeScript(ctx, w, target.api)
		}
	}
	if err := write(ctx, &types); err != nil {
		return err
	}
	out := target.out
	if out == "" {
		_, err := stdout.Write(types.Bytes())
		return err
	}
	// The client is a source file of the project, read by its tools.
	if err := os.WriteFile(out, types.Bytes(), 0o644); err != nil { //nolint:gosec
		return fmt.Errorf("write the client: %w", err)
	}
	return nil
}
