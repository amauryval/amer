package tiles

import (
	"context"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// MergedProperty is the property of an object giving the number of records merged in it: no property
// of a layer takes its name.
const MergedProperty = "count"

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

// declared are the columns of the properties in the table of the objects.
func declared(properties []schema.TileProperty) string {
	var columns strings.Builder
	for at, property := range properties {
		kind := "VARCHAR"
		switch property.Type {
		case schema.Integer:
			kind = "BIGINT"
		case schema.Decimal:
			kind = "DOUBLE"
		case schema.Boolean:
			kind = "BOOLEAN"
		}
		columns.WriteString(", " + column(at) + " " + kind)
	}
	return columns.String()
}

// propertiesQuery is the query of a tile carrying the properties, the inexact ones written as texts.
func propertiesQuery(properties []schema.TileProperty, inexact []bool) string {
	if len(properties) == 0 {
		return renderQuery
	}
	var columns, merged, named strings.Builder
	for at, property := range properties {
		name := column(at)
		columns.WriteString(", " + name)
		merged.WriteString(", CASE WHEN count(*) = 1 THEN any_value(" + name + ") END")
		if inexact[at] {
			name += "::VARCHAR"
		}
		named.WriteString(", '" + strings.ReplaceAll(property.Name, "'", "''") + "': " + name)
	}
	return queryOf(columns.String(), merged.String(), named.String())
}

// noting marks the integer properties having, among the objects read, one no double holds.
func noting(source Source, properties []schema.TileProperty, inexact []bool) Source {
	if len(properties) == 0 {
		return source
	}
	return func(ctx context.Context, window schema.Window, visit func(schema.TileObject) error) error {
		return source(ctx, window, func(object schema.TileObject) error {
			for at, value := range object.Values {
				if number, ok := value.(int64); ok && (number > maxExact || number < -maxExact) {
					inexact[at] = true
				}
			}
			return visit(object)
		})
	}
}
