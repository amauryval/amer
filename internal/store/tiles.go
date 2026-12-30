package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// Tiled is what the tiles of a geometry field are made of, under the filters asked.
type Tiled struct {
	SRID int
	// Key is the same for two reads of the same records.
	Key string
	// Read gives to visit the objects of a window, in one read of the database.
	Read func(ctx context.Context, window schema.Window, visit func(schema.TileObject) error) error
	// Extent counts the records having a geometry and gives the box holding them, nil without any.
	Extent func(ctx context.Context) (int64, *schema.Box, error)
}

// Tiled checks what is asked of the tiles of a field, ErrNotFound when the caller reads no such geometry.
func (s *Store) Tiled(ctx context.Context, table, field string, who rules.Who, params url.Values) (Tiled, error) {
	var tiled Tiled
	err := s.readTiles(ctx, table, field, who, params, func(_ context.Context, _ querier, query *rules.TileQuery) error {
		tiled = Tiled{SRID: query.SRID, Key: query.Key}
		return nil
	})
	tiled.Read = func(ctx context.Context, window schema.Window, visit func(schema.TileObject) error) error {
		return s.readTiles(ctx, table, field, who, params,
			func(ctx context.Context, db querier, query *rules.TileQuery) error {
				return readObjects(ctx, db, query.Statement(window), visit)
			})
	}
	tiled.Extent = func(ctx context.Context) (count int64, box *schema.Box, err error) {
		err = s.readTiles(ctx, table, field, who, params,
			func(ctx context.Context, db querier, query *rules.TileQuery) error {
				count, box, err = readExtent(ctx, db, query.Extent())
				return err
			})
		return count, box, err
	}
	return tiled, err
}

func readExtent(ctx context.Context, db querier, statement rules.Statement) (int64, *schema.Box, error) {
	var count int64
	var xmin, xmax, ymin, ymax sql.NullFloat64
	err := db.QueryRowContext(ctx, statement.SQL, statement.Args...).Scan(&count, &xmin, &xmax, &ymin, &ymax)
	if err != nil {
		return 0, nil, fmt.Errorf("read the extent: %w", err)
	}
	if count == 0 {
		return 0, nil, nil
	}
	return count, &schema.Box{XMin: xmin.Float64, XMax: xmax.Float64, YMin: ymin.Float64, YMax: ymax.Float64}, nil
}

func (s *Store) readTiles(ctx context.Context, table, field string, who rules.Who, params url.Values,
	fn func(context.Context, querier, *rules.TileQuery) error,
) error {
	return s.readRecords(ctx, table, who, func(ctx context.Context, r records) error {
		query, problems, found := r.view.Tile(field, params)
		if !found {
			return ErrNotFound
		}
		if problems != nil {
			return &InvalidError{Problems: problems}
		}
		return fn(ctx, r.db, query)
	})
}

func readObjects(ctx context.Context, db querier, statement rules.Statement,
	visit func(schema.TileObject) error,
) (err error) {
	rows, err := db.QueryContext(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return fmt.Errorf("read the objects: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	var object schema.TileObject
	var geometry sql.NullString
	for rows.Next() {
		if err := rows.Scan(&object.ID, &object.Count, &geometry, &object.X, &object.Y); err != nil {
			return fmt.Errorf("read an object: %w", err)
		}
		object.Geometry = geometry.String
		if err := visit(object); err != nil {
			return err
		}
	}
	return rows.Err()
}
