package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

const (
	tileType      = "application/vnd.mapbox-vector-tile"
	extentPattern = "/api/table/{table}/tiles/{field}"
	tilePattern   = extentPattern + "/{z}/{x}/{y}"
)

// TileSources reads what the tiles of a geometry field are made of.
type TileSources interface {
	Tiled(ctx context.Context, table, field string, who rules.Who, params url.Values) (store.Tiled, error)
}

// TileMaker makes a tile, nil when it shows nothing, converts a box of a projection to WGS 84, nil
// when nothing of it can be, and measures a geometry on the ground.
type TileMaker interface {
	Make(ctx context.Context, layer tiles.Layer, tile tiles.Tile) ([]byte, error)
	Bounds(ctx context.Context, srid int, box schema.Box) (*schema.Box, error)
	Measure(ctx context.Context, srid int, geometry string) (schema.Measures, error)
}

// Extent is where the records of a geometry field are.
type Extent struct {
	Bounds *[4]float64 `json:"bounds"` // west, south, east, north in degrees of WGS 84, null without any
	Count  int64       `json:"count"`  // the records having a geometry
}

func (s *server) tileRoutes() []Route {
	return []Route{
		{Method: http.MethodGet, Pattern: extentPattern, Access: AccessAdmin, handle: s.readExtent},
		{Method: http.MethodGet, Pattern: tilePattern, Access: AccessAdmin, handle: s.readTile},
	}
}

// readTile serves one vector tile of a geometry field.
//
//	@Summary		A vector tile of a geometry field
//	@Description	One tile of the Web Mercator grid, as MVT: a layer named after the field, its objects having the id of
//	@Description	their record, and count when several smaller than a pixel are merged. It takes the filters and the search
//	@Description	of the list of the table.
//	@Tags			amer
//	@Produce		application/vnd.mapbox-vector-tile
//	@Param			table		path		string	true	"table"
//	@Param			field		path		string	true	"geometry field"
//	@Param			z			path		int		true	"zoom, 0 to 22"
//	@Param			x			path		int		true	"column"
//	@Param			y			path		int		true	"row, from the north"
//	@Param			search		query		string	false	"words looked for"
//	@Param			search_in	query		string	false	"texts they are looked for in"
//	@Success		200			{file}		file
//	@Success		204			"nothing in the tile"
//	@Failure		400			{object}	Problem
//	@Failure		401			{object}	Problem
//	@Failure		403			{object}	Problem
//	@Failure		404			{object}	Problem
//	@Failure		405			{object}	Problem
//	@Failure		422			{object}	Problem
//	@Failure		500			{object}	Problem
//	@Failure		503			{object}	Problem
//	@x-access		"admin"
//	@Router			/table/{table}/tiles/{field}/{z}/{x}/{y} [get]
func (s *server) readTile(w http.ResponseWriter, r *http.Request) {
	content, err := s.tile(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	header := w.Header()
	header.Set("Cache-Control", "no-store")
	if content == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	header.Set("Content-Type", tileType)
	if _, err := w.Write(content); err != nil {
		s.logFailure(r, slog.LevelDebug, "write the answer", err)
	}
}

func (s *server) tile(r *http.Request) ([]byte, error) {
	tile, found := tiles.ParseTile(r.PathValue("z"), r.PathValue("x"), r.PathValue("y"))
	if !found {
		return nil, store.ErrNotFound
	}
	tiled, err := s.tiled(r)
	if err != nil {
		return nil, err
	}
	table, field := r.PathValue("table"), r.PathValue("field")
	return s.tiles.Make(r.Context(), tiles.Layer{Table: table, Name: field, SRID: tiled.SRID, Key: tiled.Key,
		Source: tiled.Read}, tile)
}

// tiled reads what the request asks of the geometry field it names.
func (s *server) tiled(r *http.Request) (store.Tiled, error) {
	params, err := queryParams(r)
	if err != nil {
		return store.Tiled{}, err
	}
	caller, err := identify(r)
	if err != nil {
		return store.Tiled{}, err
	}
	return s.tileSources.Tiled(r.Context(), r.PathValue("table"), r.PathValue("field"), rightsOf(caller), params)
}

// readExtent serves where the records of a geometry field are.
//
//	@Summary		Where the records of a geometry field are
//	@Description	The box holding the geometries, in degrees of WGS 84 whatever the projection of the field, within what a
//	@Description	Web Mercator map shows, and the number of records having one. It takes the filters and the search of the
//	@Description	list of the table.
//	@Tags			amer
//	@Produce		json
//	@Param			table		path		string	true	"table"
//	@Param			field		path		string	true	"geometry field"
//	@Param			search		query		string	false	"words looked for"
//	@Param			search_in	query		string	false	"texts they are looked for in"
//	@Success		200			{object}	Extent
//	@Failure		400			{object}	Problem
//	@Failure		401			{object}	Problem
//	@Failure		403			{object}	Problem
//	@Failure		404			{object}	Problem
//	@Failure		405			{object}	Problem
//	@Failure		422			{object}	Problem
//	@Failure		500			{object}	Problem
//	@Failure		503			{object}	Problem
//	@x-access		"admin"
//	@Router			/table/{table}/tiles/{field} [get]
func (s *server) readExtent(w http.ResponseWriter, r *http.Request) {
	extent, err := s.extent(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, extent)
}

func (s *server) extent(r *http.Request) (Extent, error) {
	tiled, err := s.tiled(r)
	if err != nil {
		return Extent{}, err
	}
	count, box, err := tiled.Extent(r.Context())
	if err != nil || box == nil {
		return Extent{Count: count}, err
	}
	shown, err := s.tiles.Bounds(r.Context(), tiled.SRID, *box)
	if err != nil || shown == nil {
		return Extent{Count: count}, err
	}
	return Extent{Bounds: &[4]float64{shown.XMin, shown.YMin, shown.XMax, shown.YMax}, Count: count}, nil
}
