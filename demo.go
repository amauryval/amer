package amer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/amauryval/amer/internal/demo"
)

// checkDemo refuses the demonstration beside the migrations of a project, whose structure it would
// change.
func (a *App) checkDemo() error {
	if a.options.Demo && (a.options.Migrations != nil || a.options.WriteMigrations != "") {
		return errors.New("the demonstration cannot be loaded beside the migrations of a project")
	}
	return nil
}

// loadDemo loads the demonstration when asked, the instance going on when it has tables.
func (a *App) loadDemo(ctx context.Context, target demo.Target) error {
	if !a.options.Demo {
		return nil
	}
	tables, err := demo.Load(ctx, target, time.Now())
	switch {
	case errors.Is(err, demo.ErrNotEmpty):
		a.options.Logger.Info("The demonstration is not loaded: the instance already has tables")
	case err != nil:
		return fmt.Errorf("load the demonstration: %w", err)
	default:
		a.options.Logger.Info("The demonstration is loaded", "tables", tables)
	}
	return nil
}
