package analysis

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/amauryval/amer/internal/duck"
)

// answer opens the DuckDB of one question, reads its sources into it, closes it to the outside and
// asks. Nothing of it stays once it returns, read having panicked or not.
func (a *Analyzer) answer(ctx context.Context, asked Analysis, read func(*sql.Rows) error) (err error) {
	files, spatial, err := a.filesOf(ctx, asked.Sources)
	if err != nil {
		return a.failure(ctx, err)
	}
	engine := a.plain
	if asked.Spatial || spatial {
		engine = a.spatial
		// Opened once for all, so that a missing extension is downloaded or told.
		if _, err := engine.Open(ctx, a.base); err != nil {
			return a.failure(ctx, unavailable(err))
		}
	}
	if err := os.MkdirAll(a.scratch, 0o700); err != nil {
		return fmt.Errorf("create the directory of the questions: %w", err)
	}
	temporary, err := os.MkdirTemp(a.scratch, "")
	if err != nil {
		return fmt.Errorf("create the directory of a question: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temporary)) }()
	var filling error
	db, err := engine.Fresh(ctx, temporary, func(ctx context.Context, db *sql.DB) error {
		filling = a.fill(ctx, db, files, asked.Sources)
		return filling
	})
	if err != nil {
		if filling == nil {
			err = unavailable(err)
		}
		return a.failure(ctx, err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	return a.ask(ctx, db, asked, read)
}

func unavailable(err error) error {
	if errors.Is(err, ErrUnavailable) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrUnavailable, err)
}

// fill reads each source into what bears its name.
func (a *Analyzer) fill(ctx context.Context, db *sql.DB, files []fileSource, sources map[string]Source) (err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("take a connection of DuckDB: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	for _, file := range files {
		query := "CREATE TABLE " + duck.Identifier(file.name) + " AS " + file.query
		if _, err := conn.ExecContext(ctx, query); err != nil {
			return blamed(ErrUnreadable, fmt.Errorf("load %q: %w", file.name, err))
		}
	}
	if _, err := conn.ExecContext(ctx, "CREATE SCHEMA "+stagingName); err != nil {
		return fmt.Errorf("make room for the records: %w", err)
	}
	for i, name := range slices.Sorted(maps.Keys(sources)) {
		if sources[name].file != "" {
			continue
		}
		if err := a.gather(ctx, conn, name, fmt.Sprintf("r%d", i), sources[name]); err != nil {
			return fmt.Errorf("the source %q: %w", name, err)
		}
	}
	return nil
}

// ask runs the question, then gives its rows to read.
func (a *Analyzer) ask(ctx context.Context, db *sql.DB, asked Analysis,
	read func(*sql.Rows) error,
) (err error) {
	rows, err := db.QueryContext(ctx, asked.Query, asked.Args...)
	if err != nil {
		return a.failure(ctx, blamed(ErrQuestion, err))
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	if err := read(rows); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return a.failure(ctx, blamed(ErrQuestion, err))
	}
	return nil
}
