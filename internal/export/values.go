package export

import (
	"context"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// The most records and bytes of geometries converted at once.
const (
	batchRows  = 1000
	batchBytes = 4 << 20
)

// batch holds the records waiting for their geometries to be converted.
type batch struct {
	sheet *Sheet
	rows  [][]any
	to    *schema.Projection
	bytes int
}

// each gives to visit the values of every record as the file holds them: a geometry is its GeoJSON
// text in the projection of the file, or nil; another value is that of a read.
func (s *Sheet) each(ctx context.Context, rows Rows, visit func([]any) error) error {
	b := &batch{sheet: s}
	b.reset()
	converting := slices.ContainsFunc(s.columns, s.moved)
	err := rows(ctx, s.columns, func(stored []any) error {
		b.add(stored)
		if converting && len(b.rows) < batchRows && b.bytes < batchBytes {
			return nil
		}
		return b.flush(ctx, visit)
	})
	if err != nil {
		return err
	}
	return b.flush(ctx, visit)
}

func (b *batch) reset() {
	b.rows, b.to, b.bytes = b.rows[:0], &schema.Projection{SRID: b.sheet.srid}, 0
}

func (b *batch) add(stored []any) {
	row := make([]any, len(stored))
	for i, column := range b.sheet.columns {
		switch {
		case !isGeometry(column):
			row[i] = column.Field.Serve(stored[i])
		case b.sheet.moved(column):
			if text, ok := stored[i].(string); ok {
				b.bytes += len(text)
			}
			row[i] = b.to.Add(stored[i], column.Field.SRID, false)
		default:
			row[i] = stored[i]
		}
	}
	b.rows = append(b.rows, row)
}

func (b *batch) flush(ctx context.Context, visit func([]any) error) error {
	if len(b.to.Geometries) > 0 {
		if err := b.sheet.convert(ctx, b.to); err != nil {
			return err
		}
	}
	for _, row := range b.rows {
		for i, value := range row {
			if moved, ok := value.(*schema.Projected); ok {
				row[i] = nil
				if text, converted := moved.Converted(); converted {
					row[i] = text
				}
			}
		}
		if err := visit(row); err != nil {
			return err
		}
	}
	b.reset()
	return nil
}
