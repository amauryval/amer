package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/amauryval/amer"
)

// generate writes the TypeScript client to out, or to stdout when out is "", once it is whole.
func generate(ctx context.Context, app *amer.App, out string, stdout io.Writer) error {
	var types bytes.Buffer
	if err := app.GenerateTypeScript(ctx, &types); err != nil {
		return err
	}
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
