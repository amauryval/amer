package rules

import (
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// ParamGeometry says how the geometries of a read are written.
const ParamGeometry = "geometry"

// The values of the geometry parameter, GeoJSON when it is not given.
const (
	GeometryAsGeoJSON = "geojson"
	GeometryAsWKT     = "wkt"
)

// asWKT reads the geometry parameter.
func asWKT(texts []string, p *schema.Problems) bool {
	values := []string{GeometryAsGeoJSON, GeometryAsWKT}
	if len(texts) > 0 && !slices.Contains(values, texts[0]) {
		p.Add(ParamGeometry, schema.CodeValues, map[string]any{"values": values})
		return false
	}
	return len(texts) > 0 && texts[0] == GeometryAsWKT
}

// WritingWKT is the view whose records give their geometries as WKT when wkt.
func (v *View) WritingWKT(wkt bool) *View {
	written := *v
	written.wkt = wkt
	return &written
}
