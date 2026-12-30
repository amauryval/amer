package api

import (
	"net/http"

	"github.com/amauryval/amer/internal/schema"
)

const (
	keySRID     = "srid"
	keyGeometry = "geometry"
)

// GeometryToMeasure is a GeoJSON geometry and the projection of its coordinates.
type GeometryToMeasure struct {
	SRID     int            `json:"srid"`
	Geometry map[string]any `json:"geometry"`
}

func (s *server) measureRoutes() []Route {
	return []Route{
		{Method: http.MethodPost, Pattern: "/api/geometry/measure", Access: AccessAdmin, handle: s.measureGeometry},
	}
}

// measureGeometry serves what a geometry measures on the ground.
//
//	@Summary		What a geometry measures on the ground
//	@Description	Measures a GeoJSON geometry of the projection given, saved or not, on the ellipsoid of WGS 84: the
//	@Description	length of its lines and the perimeter of its polygons, holes included, in metres, their area without the
//	@Description	holes in square metres, and the longitude and latitude of a lone point. Each is null when the geometry has
//	@Description	nothing of the kind, all of them when it cannot be converted. Altitudes are ignored. Nothing is stored.
//	@Tags			amer
//	@Accept			json
//	@Produce		json
//	@Param			body	body		GeometryToMeasure	true	"The geometry and its projection"
//	@Success		200		{object}	schema.Measures
//	@Failure		400		{object}	Problem
//	@Failure		401		{object}	Problem
//	@Failure		403		{object}	Problem
//	@Failure		405		{object}	Problem
//	@Failure		413		{object}	Problem
//	@Failure		422		{object}	Problem
//	@Failure		429		{object}	Problem
//	@Failure		500		{object}	Problem
//	@Failure		503		{object}	Problem
//	@x-access		"admin"
//	@Router			/geometry/measure [post]
func (s *server) measureGeometry(w http.ResponseWriter, r *http.Request) {
	srid, geometry, err := geometryToMeasure(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	measures, err := s.tiles.Measure(r.Context(), srid, geometry)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, measures)
}

func geometryToMeasure(r *http.Request) (int, string, error) {
	body, err := writtenBody(r)
	if err != nil {
		return 0, "", err
	}
	var p problems
	p.bodyKeys(body, keySRID, keyGeometry)
	given, present := body[keySRID]
	srid := p.wholeNumber(keySRID, given, present, 1)
	var geometry string
	if value, present := body[keyGeometry]; !present {
		p.Add(keyGeometry, schema.CodeRequired, nil)
	} else if stored, ok := schema.AnyGeometry(value); ok {
		geometry = stored
	} else {
		p.wrongType(keyGeometry, string(schema.Geometry))
	}
	return int(srid), geometry, p.err()
}
