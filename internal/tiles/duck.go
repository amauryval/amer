package tiles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/duckdb/duckdb-go/v2"
)

const (
	memoryLimit = "256MB"
	installWait = 2 * time.Minute
	retryAfter  = time.Minute
)

// engine is the DuckDB of an instance, in memory, opened at the first tile.
type engine struct {
	dir    string
	logger *slog.Logger
	// lock holds one value while the engine is opened or closed, so that a wait for it can be given up.
	lock     chan struct{}
	db       *sql.DB
	failedAt time.Time
}

func newEngine(dir string, logger *slog.Logger) *engine {
	return &engine{dir: dir, logger: logger, lock: make(chan struct{}, 1)}
}

// started is the outcome of an opening.
type started struct {
	db  *sql.DB
	err error
}

// startWithin gives up when ctx ends: DuckDB does not interrupt a download, which then ends by
// itself, within minutes, and is thrown away.
func (e *engine) startWithin(ctx context.Context) (*sql.DB, error) {
	done := make(chan started)
	go func() {
		db, err := e.start(ctx)
		select {
		case done <- started{db, err}:
		case <-ctx.Done():
			if db != nil {
				if err := db.Close(); err != nil {
					e.logger.Debug("close DuckDB given up", "error", err)
				}
			}
		}
	}()
	select {
	case opened := <-done:
		return opened.db, opened.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// open returns the database, opening it when it is not, unless it failed a short while ago. base
// bounds the download of the extension, which outlives the request asking for it.
func (e *engine) open(ctx, base context.Context) (*sql.DB, error) {
	select {
	case e.lock <- struct{}{}:
		defer func() { <-e.lock }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if e.db != nil {
		return e.db, nil
	}
	if time.Since(e.failedAt) < retryAfter {
		return nil, ErrUnavailable
	}
	installing, cancel := context.WithTimeout(base, installWait)
	defer cancel()
	db, err := e.startWithin(installing)
	if err != nil {
		e.failedAt = time.Now()
		e.logger.Warn("The tiles are unavailable: the spatial extension of DuckDB cannot be loaded",
			"directory", e.extensions(), "error", err)
		return nil, errors.Join(ErrUnavailable, err)
	}
	e.db = db
	return db, nil
}

func (e *engine) extensions() string {
	return filepath.Join(e.dir, "extensions")
}

func (e *engine) start(ctx context.Context) (_ *sql.DB, err error) {
	connector, err := duckdb.NewConnector("", nil)
	if err != nil {
		return nil, fmt.Errorf("open DuckDB: %w", err)
	}
	db := sql.OpenDB(connector)
	defer func() {
		if err != nil {
			err = errors.Join(err, db.Close())
		}
	}()
	db.SetMaxOpenConns(slots())
	if err := e.load(ctx, db); err != nil {
		return nil, err
	}
	return db, e.lockDown(ctx, db)
}

// load loads the spatial extension, downloaded when the directory holds none.
func (e *engine) load(ctx context.Context, db *sql.DB) error {
	if err := run(ctx, db, "SET extension_directory = "+literal(e.extensions()),
		"SET autoinstall_known_extensions = false", "SET autoload_known_extensions = false"); err != nil {
		return err
	}
	if run(ctx, db, "LOAD spatial") == nil {
		return nil
	}
	return run(ctx, db, "INSTALL spatial", "LOAD spatial")
}

// lockDown bounds what DuckDB takes and reaches, once the extension is loaded.
func (e *engine) lockDown(ctx context.Context, db *sql.DB) error {
	return run(ctx, db,
		"SET memory_limit = "+literal(memoryLimit),
		fmt.Sprintf("SET threads = %d", max(1, runtime.NumCPU()/2)),
		"SET temp_directory = "+literal(filepath.Join(e.dir, "tmp")),
		"SET enable_external_access = false",
		"SET lock_configuration = true")
}

func (e *engine) close() error {
	e.lock <- struct{}{}
	defer func() { <-e.lock }()
	if e.db == nil {
		return nil
	}
	db := e.db
	e.db = nil
	return db.Close()
}

// slots is how many tiles are made at once.
func slots() int {
	return max(2, runtime.NumCPU()/2)
}

func run(ctx context.Context, db *sql.DB, statements ...string) error {
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}

func literal(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}
