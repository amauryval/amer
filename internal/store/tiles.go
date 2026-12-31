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
	// Table is the real name of the table, Field the name the geometry field is served by.
	Table, Field string
	SRID         int
	Shape        schema.Shape
	// Properties are what the objects carry, in the order of their values.
	Properties []schema.TileProperty
	// Key is the same for two reads of the same records and properties.
	Key string
	// Read gives to visit the objects of a window, in one read of the database.
	Read func(ctx context.Context, window schema.Window, visit func(schema.TileObject) error) error
	// Extent counts the records having a geometry and gives the box holding them, nil without any.
	Extent func(ctx context.Context) (int64, *schema.Box, error)
}

// Tiled checks what is asked of the tiles of a field, ErrNotFound when the caller reads no such
// geometry. What it gives reads under the same schema, or fails with ErrSchemaMoved.
func (s *Store) Tiled(ctx context.Context, table, field string, who rules.Who, params url.Values) (Tiled, error) {
	tiled := Tiled{Table: table, Field: field}
	var at int
	err := s.readTiles(ctx, table, field, who, params,
		func(_ context.Context, r records, query *rules.TileQuery) error {
			at, tiled.SRID, tiled.Shape, tiled.Key = r.version, query.SRID, query.Shape, query.Key
			for _, property := range query.Properties {
				tiled.Properties = append(tiled.Properties, schema.TileProperty{Name: property.Name, Type: property.Type})
			}
			return nil
		})
	tiled.Read = func(ctx context.Context, window schema.Window, visit func(schema.TileObject) error) error {
		return s.readTiles(AtSchema(ctx, at), table, field, who, params,
			func(ctx context.Context, r records, query *rules.TileQuery) error {
				return readObjects(ctx, r.db, query.Statement(window), query.Properties, visit)
			})
	}
	tiled.Extent = func(ctx context.Context) (count int64, box *schema.Box, err error) {
		err = s.readTiles(AtSchema(ctx, at), table, field, who, params,
			func(ctx context.Context, r records, query *rules.TileQuery) error {
				count, box, err = readExtent(ctx, r.db, query.Extent())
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
	fn func(context.Context, records, *rules.TileQuery) error,
) error {
	return s.readRecords(ctx, table, who, func(ctx context.Context, r records) error {
		query, problems, found := r.view.Tile(field, params)
		if !found {
			return ErrNotFound
		}
		if problems != nil {
			return &InvalidError{Problems: problems}
		}
		return fn(ctx, r, query)
	})
}

func readObjects(ctx context.Context, db querier, statement rules.Statement, properties []*schema.Field,
	visit func(schema.TileObject) error,
) (err error) {
	rows, err := db.QueryContext(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return fmt.Errorf("read the objects: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	var object schema.TileObject
	var geometry sql.NullString
	values := make([]any, len(properties))
	targets := []any{&object.ID, &object.Count, &geometry,
		&object.Box.XMin, &object.Box.YMin, &object.Box.XMax, &object.Box.YMax}
	for i := range values {
		targets = append(targets, &values[i])
	}
	for rows.Next() {
		if err := rows.Scan(targets...); err != nil {
			return fmt.Errorf("read an object: %w", err)
		}
		object.Geometry = geometry.String
		object.Values = valuesOf(properties, values)
		if err := visit(object); err != nil {
			return err
		}
	}
	return rows.Err()
}

// valuesOf turns the stored values of a row into those of its object, nil without properties.
func valuesOf(properties []*schema.Field, stored []any) []any {
	if len(properties) == 0 {
		return nil
	}
	values := make([]any, len(stored))
	for i, value := range stored {
		values[i] = properties[i].Serve(value)
	}
	return values
}
