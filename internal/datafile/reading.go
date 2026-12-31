package datafile

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/duck"
)

const readingWait = 20 * time.Second

// ours are the failures of DuckDB that say nothing of the file.
var ours = []duckdb.ErrorType{
	duckdb.ErrorTypeOutOfMemory, duckdb.ErrorTypePermission, duckdb.ErrorTypeInternal, duckdb.ErrorTypeFatal,
	duckdb.ErrorTypeCatalog, duckdb.ErrorTypeParser, duckdb.ErrorTypeBinder, duckdb.ErrorTypeInterrupt,
}

// read asks engine on one connection, the readings bounded in number and each in time; one whose
// caller leaves, or made while the reader closes, is given up.
func (r *Reader) read(ctx context.Context, engine *duck.Engine,
	ask func(context.Context, *sql.Conn) error,
) error {
	if !r.begin() {
		return ErrUnavailable
	}
	defer r.running.Done()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(r.base, cancel)()
	db, err := engine.Open(ctx, r.base)
	if err != nil {
		return r.givenUp(err)
	}
	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return r.givenUp(ctx.Err())
	}
	bounded, stop := context.WithTimeout(ctx, readingWait)
	defer stop()
	err = asked(bounded, db, ask)
	return r.failureOf(ctx, errors.Is(bounded.Err(), context.DeadlineExceeded), engine, db, err)
}

// failureOf tells what a question that failed says to its caller; late says its time was over.
func (r *Reader) failureOf(ctx context.Context, late bool, engine *duck.Engine, db *sql.DB, err error) error {
	var failed *duckdb.Error
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return r.givenUp(ctx.Err())
	case late:
		return &Failure{Code: CodeTooLong, cause: err}
	case !errors.As(err, &failed):
		return err
	case failed.Type == duckdb.ErrorTypeFatal:
		return errors.Join(err, engine.Discard(db))
	case slices.Contains(ours, failed.Type):
		return err
	default:
		return Unreadable(ReasonContent, err)
	}
}

// isBinding reports a question naming what the file does not have.
func isBinding(err error) bool {
	var failed *duckdb.Error
	return errors.As(err, &failed) && failed.Type == duckdb.ErrorTypeBinder
}

func (r *Reader) givenUp(err error) error {
	if r.base.Err() != nil || errors.Is(err, duck.ErrClosed) {
		return ErrUnavailable
	}
	return err
}

func asked(ctx context.Context, db *sql.DB, ask func(context.Context, *sql.Conn) error) (err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("take a connection of DuckDB: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	return ask(ctx, conn)
}

// scan reads every row of a question into what visit takes.
func scan(ctx context.Context, conn *sql.Conn, width int, visit func([]any), query string, args ...any) (err error) {
	rows, err := conn.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("read a data file: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		values, targets := make([]any, width), make([]any, width)
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return fmt.Errorf("read a row of a data file: %w", err)
		}
		visit(values)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read a data file: %w", err)
	}
	return nil
}
