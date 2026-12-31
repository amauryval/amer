package api

import (
	"context"
	"net/http"
	"net/url"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	tileJSONVersion = "3.0.0"
	maxTileZoom     = 22
)

// TileSet describes the tiles of a geometry field, as TileJSON 3.0.
type TileSet struct {
	TileJSON     string        `json:"tilejson"`
	Tiles        []string      `json:"tiles"` // the whole address of the tiles, filters and fields included
	MinZoom      int           `json:"minzoom"`
	MaxZoom      int           `json:"maxzoom"`
	VectorLayers []VectorLayer `json:"vector_layers"`
	// Bounds are west, south, east, north in degrees of WGS 84, left out without any.
	Bounds *[4]float64 `json:"bounds,omitempty"`
	Count  int64       `json:"count"` // the records having a geometry
}

// VectorLayer is the layer of the tiles, and the type of each field asked: Number, Boolean, String or Number or String.
type VectorLayer struct {
	ID     string            `json:"id"`
	Fields map[string]string `json:"fields"`
}

// readTileSet describes the tiles of a geometry field.
//
//	@Summary		The tiles of a geometry field
//	@Description	A TileJSON 3.0: the whole address of the tiles, filters and fields included, their zooms, their layer
//	@Description	and its fields, the box holding the geometries in degrees of WGS 84, within what a Web Mercator map
//	@Description	shows, and the number of records having one. It tells of what the caller reads in the list of the
//	@Description	table, whose filters and search it takes. Also served under a version and a named API, by their names.
//	@Tags			amer
//	@Produce		json
//	@Param			table		path		string	true	"table"
//	@Param			field		path		string	true	"geometry field"
//	@Param			fields		query		string	false	"fields the objects carry, separated by commas"
//	@Param			search		query		string	false	"words looked for"
//	@Param			search_in	query		string	false	"texts they are looked for in"
//	@Param			as			query		string	false	"whose answer: admin, user or visitor"
//	@Success		200			{object}	TileSet
//	@Failure		400			{object}	Problem
//	@Failure		401			{object}	Problem
//	@Failure		403			{object}	Problem
//	@Failure		404			{object}	Problem
//	@Failure		405			{object}	Problem
//	@Failure		422			{object}	Problem
//	@Failure		429			{object}	Problem
//	@Failure		500			{object}	Problem
//	@Failure		503			{object}	Problem
//	@x-access		"rules"
//	@Router			/table/{table}/tiles/{field} [get]
func (s *server) readTileSet(w http.ResponseWriter, r *http.Request) {
	set, err := s.tileSet(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, set)
}

func (s *server) tileSet(r *http.Request) (TileSet, error) {
	params, who, err := tileRequest(r)
	if err != nil {
		return TileSet{}, err
	}
	var set TileSet
	err = s.atOneSchema(r, params, who, func(tiled store.Tiled) error {
		set = s.describedTiles(r, params, tableTiles(r), tiled.Field, tiled.Properties)
		set.Count, set.Bounds, err = s.where(r, tiled.SRID, tiled.Extent)
		return err
	})
	return set, err
}

// describedTiles is what the description of the tiles at path says before their records are read.
func (s *server) describedTiles(r *http.Request, params url.Values, path, layer string,
	properties []schema.TileProperty,
) TileSet {
	return TileSet{TileJSON: tileJSONVersion, Tiles: []string{s.tileAddress(r, params, path)}, MaxZoom: maxTileZoom,
		VectorLayers: []VectorLayer{{ID: layer, Fields: fieldTypes(properties)}}}
}

// where counts the records having a geometry and gives the box holding them in WGS 84, nil when
// there is none.
func (s *server) where(r *http.Request, srid int,
	extent func(context.Context) (int64, *schema.Box, error),
) (int64, *[4]float64, error) {
	count, box, err := extent(r.Context())
	if err != nil || box == nil {
		return count, nil, err
	}
	shown, err := s.tiles.Bounds(r.Context(), srid, *box)
	if err != nil || shown == nil {
		return count, nil, err
	}
	return count, &[4]float64{shown.XMin, shown.YMin, shown.XMax, shown.YMax}, nil
}

// tableTiles is the path of the tiles of the field asked, under /api and the version.
func tableTiles(r *http.Request) string {
	return "/table/" + url.PathEscape(r.PathValue("table")) + "/tiles/" + url.PathEscape(r.PathValue("field"))
}

// tileAddress is the whole address of the tiles at path, under the API and the version asked, the x,
// y and z left to be filled.
func (s *server) tileAddress(r *http.Request, params url.Values, path string) string {
	address := originOf(s.origin, r) + s.base
	if api := apiOf(r); api != "" {
		address += "/" + url.PathEscape(api)
	}
	address += "/api"
	if version := r.PathValue(pathVersion); version != "" {
		address += "/" + url.PathEscape(version)
	}
	address += path + "/{z}/{x}/{y}"
	if query := params.Encode(); query != "" {
		address += "?" + query
	}
	return address
}

func fieldTypes(properties []schema.TileProperty) map[string]string {
	types := map[string]string{}
	for _, property := range properties {
		switch property.Type {
		case schema.Integer:
			// A single integer outside the exact range makes the whole tile column text.
			types[property.Name] = "Number or String"
		case schema.Decimal:
			types[property.Name] = "Number"
		case schema.Boolean:
			types[property.Name] = "Boolean"
		default:
			types[property.Name] = "String"
		}
	}
	return types
}
