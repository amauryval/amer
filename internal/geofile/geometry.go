package geofile

import (
	"encoding/json"
	"math"
)

const (
	typePoint           = "Point"
	typeMultiPoint      = "MultiPoint"
	typeLineString      = "LineString"
	typeMultiLineString = "MultiLineString"
	typePolygon         = "Polygon"
	typeMultiPolygon    = "MultiPolygon"
	typeCollection      = "GeometryCollection"
)

// shaped is a geometry of GeoJSON, with coordinates or, for a collection, geometries.
type shaped struct {
	Type        string   `json:"type"`
	Coordinates any      `json:"coordinates,omitzero"`
	Geometries  []shaped `json:"geometries,omitzero"`
}

// multiple names the type holding several geometries of a type.
var multiple = map[string]string{
	typePoint: typeMultiPoint, typeLineString: typeMultiLineString, typePolygon: typeMultiPolygon,
}

// document writes a geometry, nil for one JSON cannot carry, as an empty point.
func document(g shaped) any {
	written, err := json.Marshal(g)
	if err != nil {
		return nil
	}
	return json.RawMessage(written)
}

// finite reports a position JSON can write.
func finite(position []float64) bool {
	for _, one := range position {
		if math.IsNaN(one) || math.IsInf(one, 0) {
			return false
		}
	}
	return true
}

// gathered is several geometries as one: the multiple form when they are of one kind, else a
// collection; nil for none.
func gathered(parts []shaped) *shaped {
	if len(parts) == 0 {
		return nil
	}
	kind := multiple[parts[0].Type]
	coordinates := make([]any, len(parts))
	for i, one := range parts {
		if multiple[one.Type] != kind {
			kind = ""
		}
		coordinates[i] = one.Coordinates
	}
	if kind == "" {
		return &shaped{Type: typeCollection, Geometries: parts}
	}
	return &shaped{Type: kind, Coordinates: coordinates}
}
