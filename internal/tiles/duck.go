package tiles

import (
	"context"
	"database/sql"
	"log/slog"
	"path/filepath"
	"runtime"

	"github.com/amauryval/amer/internal/duck"
)

const memoryLimit = "512MB"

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
		Connections: slots()*callersAtOnce + projecting,
		Spatial:     true,
		Unavailable: ErrUnavailable,
		Warning:     "The tiles are unavailable: the spatial extension of DuckDB cannot be loaded",
	}, logger)}
}

func (e *engine) open(ctx, base context.Context) (*sql.DB, error) {
	return e.Open(ctx, base)
}

// callersAtOnce is how many callers have all their slots without waiting for another.
const callersAtOnce = 4

// slots is how many tiles are made at once for one caller.
func slots() int {
	return max(2, runtime.NumCPU()/2)
}
