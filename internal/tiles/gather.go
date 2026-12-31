package tiles

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/schema"
)

// batchBytes is how much of the objects is held before being reduced, rowBytes what one weighs
// besides its geometry.
const (
	batchBytes = 16 << 20
	rowBytes   = 64
)

// batch is a part of the objects of a source, held whole until it is reduced.
type batch struct {
	connection driver.Conn
	execer     driver.ExecerContext
	// create makes the empty table of the objects, and reduce reduces what it holds.
	create, reduce string
	appender       *duckdb.Appender
	held           int
}

// gather reads the objects of the source a batch at a time, reducing each.
func gather(ctx context.Context, conn *sql.Conn, source Source, window schema.Window, create, reduce string) error {
	return conn.Raw(func(raw any) (err error) {
		connection, isConn := raw.(driver.Conn)
		execer, isExecer := raw.(driver.ExecerContext)
		if !isConn || !isExecer {
			return errors.New("not a connection of DuckDB")
		}
		held := &batch{connection: connection, execer: execer, create: create, reduce: reduce}
		defer func() { err = errors.Join(err, held.close()) }()
		if err := source(ctx, window, func(object schema.TileObject) error { return held.add(ctx, object) }); err != nil {
			return err
		}
		return held.flush(ctx)
	})
}

func (b *batch) add(ctx context.Context, object schema.TileObject) error {
	if b.appender == nil {
		if err := b.open(ctx); err != nil {
			return err
		}
	}
	var geometry driver.Value
	if object.Geometry != "" {
		geometry = object.Geometry
	}
	box := object.Box
	row := []driver.Value{object.ID, object.Count, geometry, box.XMin, box.YMin, box.XMax, box.YMax}
	for _, value := range object.Values {
		row = append(row, value)
	}
	if err := b.appender.AppendRow(row...); err != nil {
		return err
	}
	b.held += len(object.Geometry) + rowBytes
	if b.held < batchBytes {
		return nil
	}
	return b.flush(ctx)
}

// open makes a new table, a deleted row still taking memory.
func (b *batch) open(ctx context.Context) error {
	if _, err := b.execer.ExecContext(ctx, b.create, nil); err != nil {
		return fmt.Errorf("make room for the objects: %w", err)
	}
	appender, err := duckdb.NewAppender(b.connection, "temp", "main", "objects")
	if err != nil {
		return fmt.Errorf("append the objects: %w", err)
	}
	b.appender, b.held = appender, 0
	return nil
}

// flush reduces the objects held.
func (b *batch) flush(ctx context.Context) error {
	if b.appender == nil {
		return nil
	}
	if err := b.close(); err != nil {
		return fmt.Errorf("append the objects: %w", err)
	}
	if _, err := b.execer.ExecContext(ctx, b.reduce, nil); err != nil {
		return fmt.Errorf("make the tile: %w", err)
	}
	return nil
}

func (b *batch) close() error {
	if b.appender == nil {
		return nil
	}
	appender := b.appender
	b.appender = nil
	return appender.Close()
}
