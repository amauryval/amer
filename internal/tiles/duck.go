package tiles

import (
	"context"
	"database/sql"
	"log/slog"
	"path/filepath"
	"runtime"

	"github.com/amauryval/amer/internal/duck"
)

const (
	// memoryLimit holds the heaviest tiles made in all the slots at once: raising slots alone makes
	// them fail.
	memoryLimit = "1GB"
	// slots is how many tiles are made at once, whoever asks for them.
	slots = 4
	// leaving are connections for the tiles given up, whose driver returns late.
	leaving = 32
)

// engine is the DuckDB of the tiles of an instance, opened at the first tile.
type engine struct {
	*duck.Engine
	logger *slog.Logger
}

func newEngine(dir string, logger *slog.Logger) *engine {
	return &engine{logger: logger, Engine: duck.New(duck.Options{
		Extensions:  filepath.Join(dir, "extensions"),
		Temporary:   filepath.Join(dir, "tmp"),
		Memory:      memoryLimit,
		Threads:     max(1, runtime.NumCPU()/2),
		Connections: slots + leaving + projecting,
		Spatial:     true,
		Unavailable: ErrUnavailable,
		Warning:     "The tiles are unavailable: the spatial extension of DuckDB cannot be loaded",
	}, logger)}
}

func (e *engine) open(ctx, base context.Context) (*sql.DB, error) {
	return e.Open(ctx, base)
}
