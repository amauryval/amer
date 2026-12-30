package schema

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Shape is what a geometry field holds: one kind, in the simple form or the multiple one, or a collection.
type Shape string

// The shapes.
const (
	PointShape      Shape = "point"
	LineStringShape Shape = "linestring"
	PolygonShape    Shape = "polygon"
	CollectionShape Shape = "geometrycollection"
)

// GeometryFunction is the SQL function the storage gives every connection, which answers as
// GeometryOf does, NULL for none.
const GeometryFunction = "_amer_geometry"

const (
	minSRID = 1
	maxSRID = 999999
)

const collectionType = "GeometryCollection"

// geometry is the stored form, with coordinates or, for a collection, geometries.
type geometry struct {
	Type        string     `json:"type"`
	Coordinates any        `json:"coordinates,omitzero"`
	Geometries  []geometry `json:"geometries,omitzero"`
}

// geometryTypes are the GeoJSON types with coordinates, with the shape of each and what they hold.
var geometryTypes = map[string]struct {
	shape Shape
	holds func(any) bool
}{
	"Point":           {PointShape, isPosition},
	"MultiPoint":      {PointShape, listOf(isPosition, 1)},
	"LineString":      {LineStringShape, isLine},
	"MultiLineString": {LineStringShape, listOf(isLine, 1)},
	"Polygon":         {PolygonShape, isPolygon},
	"MultiPolygon":    {PolygonShape, listOf(isPolygon, 1)},
}

var (
	isLine    = listOf(isPosition, 2)
	isPolygon = listOf(isRing, 1)
)

func listOf(element func(any) bool, least int) func(any) bool {
	return func(value any) bool {
		list, ok := value.([]any)
		return ok && len(list) >= least && !slices.ContainsFunc(list, func(one any) bool { return !element(one) })
	}
}

// position reads x, y and, when given, the altitude.
func position(value any) ([]float64, bool) {
	list, ok := value.([]any)
	if !ok || len(list) < 2 || len(list) > 3 {
		return nil, false
	}
	at := make([]float64, len(list))
	for i, given := range list {
		number, isNumber := given.(json.Number)
		parsed, err := strconv.ParseFloat(string(number), 64)
		if !isNumber || err != nil {
			return nil, false
		}
		at[i] = parsed
	}
	return at, true
}

func isPosition(value any) bool {
	_, ok := position(value)
	return ok
}

func isRing(value any) bool {
	if !listOf(isPosition, 4)(value) {
		return false
	}
	list := value.([]any)
	first, _ := position(list[0])
	last, _ := position(list[len(list)-1])
	return slices.Equal(first, last)
}

// readGeometry reads a GeoJSON geometry, its numbers kept as written.
func readGeometry(data []byte) (geometry, bool) {
	var value map[string]any
	if decode(data, &value) != nil || len(value) != 2 {
		return geometry{}, false
	}
	if value["type"] == collectionType {
		return collection(value["geometries"])
	}
	return single(value)
}

// single reads a geometry with coordinates, the only kind a collection holds.
func single(value any) (geometry, bool) {
	keys, ok := value.(map[string]any)
	if !ok || len(keys) != 2 {
		return geometry{}, false
	}
	name, _ := keys["type"].(string)
	known, ok := geometryTypes[name]
	if !ok || !known.holds(keys["coordinates"]) {
		return geometry{}, false
	}
	return geometry{Type: name, Coordinates: keys["coordinates"]}, true
}

func collection(value any) (geometry, bool) {
	list, ok := value.([]any)
	if !ok {
		return geometry{}, false
	}
	parts := make([]geometry, len(list))
	for i, one := range list {
		if parts[i], ok = single(one); !ok {
			return geometry{}, false
		}
	}
	return geometry{Type: collectionType, Geometries: parts}, true
}

// convertGeometry returns the compact text of a geometry of any shape, its type first.
func convertGeometry(value any) (any, bool) {
	given, ok := convertJSON(value)
	if !ok || given == nil {
		return nil, ok
	}
	read, ok := readGeometry(given.(json.RawMessage))
	if !ok {
		return nil, false
	}
	return convertJSON(read)
}

// takes reports a stored geometry of the shape.
func (s Shape) takes(stored any) bool {
	text, _ := stored.(string)
	return ShapeOf(text) == s
}

// ShapeOf is the shape of a geometry in its stored form, read from the type it starts with, "" for
// none.
func ShapeOf(stored string) Shape {
	name, _, _ := strings.Cut(strings.TrimPrefix(stored, `{"type":"`), `"`)
	if name == collectionType {
		return CollectionShape
	}
	return geometryTypes[name].shape
}

// GeometryOf is a text in the stored form of a geometry of the shape, false when it is none.
func GeometryOf(text string, shape Shape) (string, bool) {
	value, ok := convertGeometry(json.RawMessage(text))
	if !ok || value == nil {
		return "", false
	}
	stored, _ := storeJSON(value).(string)
	return stored, shape.takes(stored)
}

// AnyGeometry is a value in the stored form of a geometry of any shape, false when it is none.
func AnyGeometry(value any) (string, bool) {
	given, ok := convertGeometry(value)
	if !ok || given == nil {
		return "", false
	}
	stored, ok := storeJSON(given).(string)
	return stored, ok
}

func geometrySQL(value string, shape Shape) string {
	return GeometryFunction + "(" + value + ", " + sqlLiteral(string(shape)) + ")"
}

// shapeCheck counts the values in place that are no geometry of the shape of the field.
func shapeCheck(field *Field, path, table, value string) Check {
	return Check{Path: path, Code: CodeShape, Params: map[string]any{"shape": string(field.Shape)},
		Query: "SELECT count(*) FROM " + table + " WHERE (" + value + ") IS NOT NULL AND " +
			geometrySQL(value, field.Shape) + " IS NULL"}
}

// locate copies to a geometry field its shape and the code of its projection.
func locate(field *Field, said fieldBlock) error {
	shapes := []Shape{PointShape, LineStringShape, PolygonShape, CollectionShape}
	switch {
	case said.shape == nil:
		return refusal("shape", CodeRequired, nil, "a geometry says its shape")
	case !slices.Contains(shapes, *said.shape):
		return refusal("shape", CodeValues, map[string]any{"values": shapes}, "unknown shape %q", *said.shape)
	case said.srid == nil:
		return refusal("srid", CodeRequired, nil, "a geometry says its srid")
	case *said.srid != math.Trunc(*said.srid):
		return wrongValue("srid", *said.srid, Integer)
	case *said.srid < minSRID:
		return refusal("srid", CodeMin, map[string]any{"min": minSRID}, "srid is under %d", minSRID)
	case *said.srid > maxSRID:
		return refusal("srid", CodeMax, map[string]any{"max": maxSRID}, "srid is over %d", maxSRID)
	}
	field.Shape, field.SRID = *said.shape, int(*said.srid)
	return nil
}

// sameGeometry reports two fields declaring the same shape and projection, or none.
func sameGeometry(a, b *Field) bool {
	return a.Shape == b.Shape && a.SRID == b.SRID
}
