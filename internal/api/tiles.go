package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

const (
	tileType      = "application/vnd.mapbox-vector-tile"
	extentPattern = "/table/{table}/tiles/{field}"
	tilePattern   = extentPattern + "/{z}/{x}/{y}"
	// keptOwn lets the browser alone keep a tile, asking again whether it changed.
	keptOwn = "private, no-cache"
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

// tileRoutesUnder are the routes of the tiles, those of /api or of its versions.
func (s *server) tileRoutesUnder(base string) []Route {
	return []Route{
		{Method: http.MethodGet, Pattern: base + extentPattern, Access: AccessRules,
			handle: s.tileLimited(s.readTileSet)},
		{Method: http.MethodGet, Pattern: base + tilePattern, Access: AccessRules, handle: s.tileLimited(s.readTile)},
	}
}

// readTile serves one vector tile of a geometry field.
//
//	@Summary		A vector tile of a geometry field
//	@Description	One tile of the Web Mercator grid, as MVT: a layer named after the field, its objects having the id of
//	@Description	their record and the fields asked, and count when several smaller than a pixel are merged, which carry
//	@Description	no field. It holds what the caller reads in the list of the table, whose filters and search it takes.
//	@Description	Also served under a version and a named API, by their names. It has its own limit of requests.
//	@Tags			amer
//	@Produce		application/vnd.mapbox-vector-tile
//	@Param			table			path		string	true	"table"
//	@Param			field			path		string	true	"geometry field"
//	@Param			z				path		int		true	"zoom, 0 to 22"
//	@Param			x				path		int		true	"column"
//	@Param			y				path		int		true	"row, from the north"
//	@Param			fields			query		string	false	"fields the objects carry, separated by commas"
//	@Param			search			query		string	false	"words looked for"
//	@Param			search_in		query		string	false	"texts they are looked for in"
//	@Param			as				query		string	false	"whose answer: admin, user or visitor"
//	@Param			If-None-Match	header		string	false	"the ETag of the tile held"
//	@Success		200				{file}		file
//	@Success		204				"nothing in the tile"
//	@Success		304				"the tile held has not changed"
//	@Failure		400				{object}	Problem
//	@Failure		401				{object}	Problem
//	@Failure		403				{object}	Problem
//	@Failure		404				{object}	Problem
//	@Failure		405				{object}	Problem
//	@Failure		422				{object}	Problem
//	@Failure		429				{object}	Problem
//	@Failure		500				{object}	Problem
//	@Failure		503				{object}	Problem
//	@x-access		"rules"
//	@Router			/table/{table}/tiles/{field}/{z}/{x}/{y} [get]
func (s *server) readTile(w http.ResponseWriter, r *http.Request) {
	content, err := s.tile(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeTile(w, r, content)
}

// writeTile answers a tile, which the browser keeps for itself alone.
func (s *server) writeTile(w http.ResponseWriter, r *http.Request, content []byte) {
	header := w.Header()
	header.Set("Cache-Control", keptOwn)
	if content == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	sum := sha256.Sum256(content)
	header.Set("Content-Type", tileType)
	header.Set("ETag", `"`+hex.EncodeToString(sum[:])+`"`)
	http.ServeContent(refusalWriter{w}, r, "", time.Time{}, bytes.NewReader(content))
}

func (s *server) tile(r *http.Request) ([]byte, error) {
	tile, found := tiles.ParseTile(r.PathValue("z"), r.PathValue("x"), r.PathValue("y"))
	if !found {
		return nil, store.ErrNotFound
	}
	params, who, err := tileRequest(r)
	if err != nil {
		return nil, err
	}
	asker := s.asker(r)
	var content []byte
	err = s.atOneSchema(r, params, who, func(tiled store.Tiled) error {
		content, err = s.tiles.Make(r.Context(), tiles.Layer{Table: tiled.Table, Name: tiled.Field, SRID: tiled.SRID,
			Properties: tiled.Properties, Key: tiled.Key, Caller: asker, Source: tiled.Read, Shape: tiled.Shape}, tile)
		return err
	})
	return content, err
}

func tileRequest(r *http.Request) (url.Values, rules.Who, error) {
	params, err := queryParams(r)
	if err != nil {
		return nil, rules.Who{}, err
	}
	who, err := readsAs(r, params[rules.ParamAs])
	return params, who, err
}

// asker is who takes a turn at making tiles. Who cannot be told apart, the provider not answering,
// counts as a visitor.
func (s *server) asker(r *http.Request) string {
	caller, err := identify(r)
	if err != nil {
		return s.askerOf(r, "")
	}
	return s.askerOf(r, caller.ID)
}

// withoutAs leaves out as, which says who reads and nothing of what; another value stays, refused.
func withoutAs(params url.Values) url.Values {
	as := params[rules.ParamAs]
	if len(as) != 1 || !slices.Contains([]string{rules.AsAdmin, rules.AsUser, rules.AsVisitor}, as[0]) {
		return params
	}
	asked := maps.Clone(params)
	delete(asked, rules.ParamAs)
	return asked
}

// atOneSchema runs use over what the request asks of the geometry field it names, again when the
// schema moved between the two.
func (s *server) atOneSchema(r *http.Request, params url.Values, who rules.Who, use func(store.Tiled) error) error {
	for {
		sources := s.tileSources
		if !lifted(r, params[rules.ParamAs]) {
			sources = s.versionAccess(apiOf(r), r.PathValue(pathVersion))
		}
		tiled, err := sources.Tiled(r.Context(), r.PathValue("table"), r.PathValue("field"), who, withoutAs(params))
		if err == nil {
			err = refuseTaken(tiled.Properties)
		}
		if err != nil {
			return err
		}
		err = use(tiled)
		if !errors.Is(err, store.ErrSchemaMoved) || r.Context().Err() != nil {
			return err
		}
	}
}

// refuseTaken refuses a property asked under a name an object of a tile already has, whatever its
// capitals, which the tile does not tell apart.
func refuseTaken(properties []schema.TileProperty, taken ...string) error {
	for i, property := range properties {
		named := func(name string) bool { return strings.EqualFold(name, property.Name) }
		if named(tiles.MergedProperty) || slices.ContainsFunc(taken, named) ||
			slices.ContainsFunc(properties[:i], func(other schema.TileProperty) bool { return named(other.Name) }) {
			return &store.InvalidError{Problems: []schema.Problem{{Path: rules.ParamFields, Code: schema.CodeUnknown}}}
		}
	}
	return nil
}
