// Package duck opens the instances of DuckDB, in memory, bounded and closed to the outside.
package duck

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/duckdb/duckdb-go/v2"
)

const (
	installWait = 2 * time.Minute
	retryAfter  = time.Minute
)

// ErrClosed is an engine asked once closed.
var ErrClosed = errors.New("DuckDB is closed")

// Options is what one instance of DuckDB may take and reach.
type Options struct {
	Extensions  string // the directory of the extensions
	Temporary   string // the directory it spills into
	Memory      string
	Threads     int
	Connections int
	Spatial     bool     // whether the spatial extension is loaded, downloaded when there is none
	Settings    []string // applied before the outside is closed
	// Unavailable is what an opening that failed answers, for a short while without trying again.
	Unavailable error
	// Warning says what is lost when it cannot be opened.
	Warning string
}

// Engine is one DuckDB, opened when first asked.
type Engine struct {
	options Options
	logger  *slog.Logger
	// lock holds one value while the engine is opened or closed, so that a wait for it can be given up.
	lock     chan struct{}
	db       *sql.DB
	failedAt time.Time
	closed   atomic.Bool
}

// New creates an engine; nothing is opened before Open.
func New(options Options, logger *slog.Logger) *Engine {
	return &Engine{options: options, logger: logger, lock: make(chan struct{}, 1)}
}

// started is the outcome of an opening.
type started struct {
	db  *sql.DB
	err error
}

// startWithin gives up when ctx ends: DuckDB does not interrupt a download, which then ends by
// itself, within minutes, and is thrown away.
func (e *Engine) startWithin(ctx context.Context) (*sql.DB, error) {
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

// Open returns the database, opening it when it is not, unless it failed a short while ago. base
// bounds the download of the extension, which outlives the request asking for it.
func (e *Engine) Open(ctx, base context.Context) (*sql.DB, error) {
	select {
	case e.lock <- struct{}{}:
		defer func() { <-e.lock }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	switch {
	case e.closed.Load():
		return nil, ErrClosed
	case e.db != nil:
		return e.db, nil
	case e.options.Unavailable != nil && time.Since(e.failedAt) < retryAfter:
		return nil, e.options.Unavailable
	}
	installing, cancel := context.WithTimeout(base, installWait)
	defer cancel()
	db, err := e.startWithin(installing)
	if err != nil {
		return nil, e.failed(err)
	}
	e.db = db
	return db, nil
}

func (e *Engine) failed(err error) error {
	if e.options.Unavailable == nil {
		return err
	}
	e.failedAt = time.Now()
	e.logger.Warn(e.options.Warning, "directory", e.options.Extensions, "error", err)
	return errors.Join(e.options.Unavailable, err)
}

func (e *Engine) start(ctx context.Context) (*sql.DB, error) {
	return e.opened(ctx, e.options.Temporary, nil)
}

// Fresh opens another database, apart from that of the engine, spilling into temporary, for its caller
// to close. fill reads the files it needs before the outside is closed to it.
func (e *Engine) Fresh(ctx context.Context, temporary string,
	fill func(context.Context, *sql.DB) error,
) (*sql.DB, error) {
	if e.closed.Load() {
		return nil, ErrClosed
	}
	return e.opened(ctx, temporary, fill)
}

func (e *Engine) opened(ctx context.Context, temporary string,
	fill func(context.Context, *sql.DB) error,
) (_ *sql.DB, err error) {
	// DuckDB creates the directory it spills into, not the ones above.
	if err := os.MkdirAll(filepath.Dir(temporary), 0o750); err != nil {
		return nil, fmt.Errorf("create the directory of DuckDB: %w", err)
	}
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
	db.SetMaxOpenConns(e.options.Connections)
	if err := e.load(ctx, db); err != nil {
		return nil, err
	}
	if err := e.bound(ctx, db, temporary); err != nil {
		return nil, err
	}
	if fill != nil {
		if err := fill(ctx, db); err != nil {
			return nil, err
		}
	}
	return db, run(ctx, db, "SET enable_external_access = false", "SET lock_configuration = true")
}

// load keeps DuckDB from taking extensions by itself, and loads the one asked.
func (e *Engine) load(ctx context.Context, db *sql.DB) error {
	if err := run(ctx, db, "SET extension_directory = "+Literal(e.options.Extensions),
		"SET autoinstall_known_extensions = false", "SET autoload_known_extensions = false"); err != nil {
		return err
	}
	if !e.options.Spatial || run(ctx, db, "LOAD spatial") == nil {
		return nil
	}
	return run(ctx, db, "INSTALL spatial", "LOAD spatial")
}

// bound bounds what DuckDB takes and reaches, once the extension is loaded.
func (e *Engine) bound(ctx context.Context, db *sql.DB, temporary string) error {
	return run(ctx, db, append([]string{
		"SET memory_limit = " + Literal(e.options.Memory),
		fmt.Sprintf("SET threads = %d", e.options.Threads),
		"SET temp_directory = " + Literal(filepath.Clean(temporary)),
	}, e.options.Settings...)...)
}

// Discard closes the database when it is still that one, so that the next Open starts another: after a
// fatal failure, DuckDB answers nothing more.
func (e *Engine) Discard(db *sql.DB) error {
	e.lock <- struct{}{}
	defer func() { <-e.lock }()
	if e.db != db {
		return nil
	}
	e.db = nil
	return db.Close()
}

// Close releases DuckDB; it is not opened again.
func (e *Engine) Close() error {
	e.lock <- struct{}{}
	defer func() { <-e.lock }()
	e.closed.Store(true)
	if e.db == nil {
		return nil
	}
	db := e.db
	e.db = nil
	return db.Close()
}

func run(ctx context.Context, db *sql.DB, statements ...string) error {
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}

// Literal writes a text as a constant of SQL.
func Literal(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}

// Identifier writes a name as an identifier of SQL.
func Identifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
