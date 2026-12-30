package tiles

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/schema"
)

// The properties of an object no property of a layer takes the name of: the number of records merged
// in it, the rank of the row it is of, and its geometry before it is drawn.
const (
	MergedProperty   = "count"
	RankProperty     = "row"
	GeometryProperty = "_geom"
)

// maxExact is the largest integer every reader of a tile keeps exact: a map reads numbers as doubles.
const maxExact = 1 << 53

// signature tells apart the tiles of the same records carrying other properties.
func signature(properties []schema.TileProperty) string {
	var written strings.Builder
	for _, property := range properties {
		written.WriteString("\x00" + property.Name + "\x00" + string(property.Type))
	}
	return written.String()
}

func column(at int) string {
	return "p" + strconv.Itoa(at)
}

// declared are the columns of the properties in the table of the objects. An integer DuckDB reads may
// be beyond 64 bits.
func declared(layer Layer) string {
	integer := "BIGINT"
	if layer.Direct != nil {
		integer = "HUGEINT"
	}
	var columns strings.Builder
	for at, property := range layer.Properties {
		kind := "VARCHAR"
		switch property.Type {
		case schema.Integer:
			kind = integer
		case schema.Decimal:
			kind = "DOUBLE"
		case schema.Boolean:
			kind = "BOOLEAN"
		}
		columns.WriteString(", " + column(at) + " " + kind)
	}
	return columns.String()
}

// inexactOf tells the integer properties having, among the objects, one no double holds.
func inexactOf(ctx context.Context, conn *sql.Conn, properties []schema.TileProperty) ([]bool, error) {
	inexact := make([]bool, len(properties))
	var asked []string
	var into []any
	for at, property := range properties {
		if property.Type == schema.Integer {
			asked = append(asked, fmt.Sprintf("coalesce(bool_or(%[1]s > %[2]d OR %[1]s < -%[2]d), false)",
				column(at), int64(maxExact)))
			into = append(into, &inexact[at])
		}
	}
	if len(asked) == 0 {
		return inexact, nil
	}
	err := conn.QueryRowContext(ctx, "SELECT "+strings.Join(asked, ", ")+" FROM objects").Scan(into...)
	if err != nil {
		return nil, fmt.Errorf("find the integers no double holds: %w", err)
	}
	return inexact, nil
}

// propertiesQuery is the query of a tile carrying the properties, the inexact ones written as texts.
func propertiesQuery(of form, properties []schema.TileProperty, inexact []bool) string {
	var columns, merged, named strings.Builder
	for at, property := range properties {
		name := column(at)
		columns.WriteString(", " + name)
		merged.WriteString(", CASE WHEN count(*) = 1 THEN any_value(" + name + ") END")
		switch {
		case inexact[at]:
			name += "::VARCHAR"
		case property.Type == schema.Integer:
			name += "::BIGINT"
		}
		named.WriteString(", " + duck.Literal(property.Name) + ": " + name)
	}
	return queryOf(of, columns.String(), merged.String(), named.String())
}
