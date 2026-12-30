package datafile

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/schema"
)

const (
	wholeTable = "amer_whole"
	rangeRows  = 20_000
)

// Wanted is a column of a file read whole: as the type in force, or as text.
type Wanted struct {
	Column string
	Type   schema.Type
}

// Stream reads every row of a file, in its order, and gives visit its rank from 1 and the values of
// the columns wanted, as a record takes them. The error of visit ends it.
func (r *Reader) Stream(ctx context.Context, src Source, wanted []Wanted,
	visit func(rank int64, values []any) error,
) (err error) {
	defer r.vanished(src, &err)
	p, err := r.profileOf(ctx, src)
	if err != nil {
		return err
	}
	path, err := r.readable(ctx, src, p)
	if err != nil {
		return err
	}
	query, err := p.whole(src, path, wanted)
	if err != nil {
		return err
	}
	return r.stream(ctx, r.engineOf(p), query, len(wanted), func(rank int64, row []any) error {
		for i := range row {
			row[i] = taken(row[i], wanted[i].Type)
		}
		return visit(rank, row)
	})
}

// Select is the question of DuckDB that reads every row of a file under the names of its columns, as
// their types in force, and whether it takes the spatial extension. It serves another DuckDB.
func (r *Reader) Select(ctx context.Context, src Source) (_ string, spatial bool, err error) {
	defer r.vanished(src, &err)
	p, err := r.profileOf(ctx, src)
	if err != nil {
		return "", false, err
	}
	path, err := r.readable(ctx, src, p)
	if err != nil {
		return "", false, err
	}
	types := p.typesInForce(src, nil)
	kinds, values := p.read(types)
	given := make([]string, len(p.columns))
	for i, one := range p.columns {
		given[i] = shown(values[i], types[i]) + " AS " + duck.Identifier(one.name)
	}
	return "SELECT " + strings.Join(given, ", ") + " FROM " + p.from(path, false, kinds), p.spatial, nil
}

// whole is the question reading the columns wanted of every row.
func (p *profile) whole(src Source, path string, wanted []Wanted) (string, error) {
	types := p.typesInForce(src, nil)
	kinds, values := p.read(types)
	given := make([]string, len(wanted))
	for i, one := range wanted {
		found := p.find(one.Column)
		if found == nil {
			return "", fmt.Errorf("the file has no column %q", one.Column)
		}
		at := 0
		for p.columns[at].name != one.Column {
			at++
		}
		switch {
		case one.Type == types[at]:
			given[i] = shown(values[at], one.Type)
		case p.csv != nil:
			kinds[at], given[i] = textKind, duck.Identifier(one.Column)
		default:
			given[i] = "CAST(" + shown(values[at], types[at]) + " AS VARCHAR)"
		}
	}
	return "SELECT " + strings.Join(given, ", ") + " FROM " + p.from(path, false, kinds), nil
}

// stream runs a question over a whole file. Its answer is first kept in a table of the connection,
// which DuckDB bounds in memory and spills, within the time of a reading; its rows are then taken by
// ranges, at the pace of the caller.
func (r *Reader) stream(ctx context.Context, engine *duck.Engine, query string, width int,
	visit func(int64, []any) error,
) (err error) {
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
	case r.streams <- struct{}{}:
		defer func() { <-r.streams }()
	case <-ctx.Done():
		return r.givenUp(ctx.Err())
	}
	return asked(ctx, db, func(ctx context.Context, conn *sql.Conn) (err error) {
		bounded, stop := context.WithTimeout(ctx, readingWait)
		defer stop()
		if _, err := conn.ExecContext(bounded, "CREATE OR REPLACE TEMP TABLE "+wholeTable+" AS "+query); err != nil {
			return r.failureOf(ctx, errors.Is(bounded.Err(), context.DeadlineExceeded), engine, db,
				fmt.Errorf("read a data file: %w", err))
		}
		// The connection goes back to the pool, without the table.
		defer func() {
			_, dropped := conn.ExecContext(context.WithoutCancel(ctx), "DROP TABLE "+wholeTable)
			err = errors.Join(err, dropped)
		}()
		return r.ranged(ctx, conn, width, visit)
	})
}

// ranged visits the rows of the table kept, in its order.
func (r *Reader) ranged(ctx context.Context, conn *sql.Conn, width int, visit func(int64, []any) error) error {
	var rank int64
	for {
		first := rank
		var failed error
		err := scan(ctx, conn, width, func(row []any) {
			rank++
			if failed == nil {
				failed = visit(rank, row)
			}
		}, "SELECT * FROM "+wholeTable+" WHERE rowid >= ? AND rowid < ? ORDER BY rowid", first, first+rangeRows)
		switch {
		case ctx.Err() != nil:
			return r.givenUp(ctx.Err())
		case failed != nil || err != nil:
			return cmp.Or(failed, err)
		case rank-first < rangeRows:
			return nil
		}
	}
}

// taken is a value scanned as a record takes it: an integer keeps every digit, one SQLite cannot
// hold is left as it is, to be refused.
func taken(value any, typ schema.Type) any {
	switch v := value.(type) {
	case *big.Int:
		if v.IsInt64() {
			return v.Int64()
		}
	case string:
		switch typ {
		case schema.JSON, schema.Geometry:
			return document(v)
		case schema.Integer:
			if number, err := strconv.ParseInt(v, 10, 64); err == nil {
				return number
			}
		}
	}
	return value
}
