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

// ParamSRID asks the geometries of a read in the projection of that EPSG code.
const ParamSRID = "srid"

// asSRID reads the srid parameter, nil when it is not given.
func asSRID(texts []string, p *schema.Problems) *schema.Projection {
	if len(texts) == 0 {
		return nil
	}
	srid, problem := schema.ParseSRID(texts[0])
	if problem != nil {
		p.Add(ParamSRID, problem.Code, problem.Params)
		return nil
	}
	return &schema.Projection{SRID: srid}
}

// Projecting is the view whose records give to what is to be converted, itself when to is nil.
func (v *View) Projecting(to *schema.Projection) *View {
	written := *v
	written.to = to
	if to != nil && slices.ContainsFunc(v.fields, func(field *schema.Field) bool {
		return field.Type == schema.Geometry && field.SRID != to.SRID
	}) {
		to.Needed = true
	}
	return &written
}

// WritingWKT is the view whose records give their geometries as WKT when wkt.
func (v *View) WritingWKT(wkt bool) *View {
	written := *v
	written.wkt = wkt
	return &written
}
