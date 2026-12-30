package api

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

const (
	tileContent  = "vector tile"
	tileTarget   = "/api/table/items/tiles/a/3/5/6"
	extentTarget = "/api/table/items/tiles/a"
)

type fakeTileSources struct {
	tiled  store.Tiled
	err    error
	table  string
	field  string
	who    rules.Who
	params url.Values
}

func (f *fakeTileSources) Tiled(_ context.Context, table, field string, who rules.Who, params url.Values) (store.Tiled, error) {
	f.table, f.field, f.who, f.params = table, field, who, params
	return f.tiled, f.err
}

type fakeTileMaker struct {
	content    []byte
	err        error
	layer      tiles.Layer
	tile       tiles.Tile
	bounds     *schema.Box
	boundsErr  error
	bounded    bool
	srid       int
	box        schema.Box
	geometry   string
	measures   schema.Measures
	measureErr error
}

func (f *fakeTileMaker) Make(_ context.Context, layer tiles.Layer, tile tiles.Tile) ([]byte, error) {
	f.layer, f.tile = layer, tile
	return f.content, f.err
}

func (f *fakeTileMaker) Bounds(_ context.Context, srid int, box schema.Box) (*schema.Box, error) {
	f.bounded, f.srid, f.box = true, srid, box
	return f.bounds, f.boundsErr
}

func (f *fakeTileMaker) Measure(_ context.Context, srid int, geometry string) (schema.Measures, error) {
	f.srid, f.geometry = srid, geometry
	return f.measures, f.measureErr
}

func setupTileAPI(t *testing.T, signIn SignIn, sources TileSources, maker TileMaker) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{SignIn: signIn, TileSources: sources, Tiles: maker})
	return handler
}

func setupExtent(count int64, box *schema.Box) func(context.Context) (int64, *schema.Box, error) {
	return func(context.Context) (int64, *schema.Box, error) { return count, box, nil }
}

func Test_server_tiles(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		caller     auth.Caller
		sourcesErr error
		makerErr   error
		wantStatus int
		wantBody   string
	}{
		{name: "signed out", target: tileTarget, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "not an administrator", target: tileTarget, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "zoom 23", target: "/api/table/items/tiles/a/23/0/0", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a negative zoom", target: "/api/table/items/tiles/a/-1/0/0", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a column out of the grid", target: "/api/table/items/tiles/a/1/2/0", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a row out of the grid", target: "/api/table/items/tiles/a/1/0/2", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a letter for the column", target: "/api/table/items/tiles/a/1/x/0", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a field not read", target: tileTarget, caller: callerAdmin, sourcesErr: store.ErrNotFound,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a refused parameter", target: tileTarget, caller: callerAdmin,
			sourcesErr: &store.InvalidError{Problems: []schema.Problem{{Path: "sort", Code: schema.CodeUnknown}}},
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"sort","code":"unknown"}]}}`},
		{name: "an unknown projection", target: tileTarget, caller: callerAdmin,
			makerErr:   &tiles.UnknownProjectionError{SRID: 1234},
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"unknown_srid","params":{"srid":1234}}`},
		{name: "the tiles unavailable", target: tileTarget, caller: callerAdmin, makerErr: tiles.ErrUnavailable,
			wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857}, err: c.sourcesErr}
			maker := &fakeTileMaker{content: []byte(tileContent), err: c.makerErr}
			handler := setupTileAPI(t, &fakeSignIn{caller: c.caller}, sources, maker)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_tiles_answer(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		content    []byte
		wantStatus int
		wantType   string
	}{
		{name: "the first tile", target: "/api/table/items/tiles/a/0/0/0", content: []byte(tileContent),
			wantStatus: http.StatusOK, wantType: tileType},
		{name: "the deepest zoom", target: "/api/table/items/tiles/a/22/0/0", content: []byte(tileContent),
			wantStatus: http.StatusOK, wantType: tileType},
		{name: "the last tile of its zoom", target: "/api/table/items/tiles/a/2/3/3", content: []byte(tileContent),
			wantStatus: http.StatusOK, wantType: tileType},
		{name: "nothing in the tile", target: tileTarget, wantStatus: http.StatusNoContent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			maker := &fakeTileMaker{content: c.content}
			handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, &fakeTileSources{}, maker)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			assert.Equal(t, c.wantType, rec.Header().Get("Content-Type"))
			assert.Equal(t, string(c.content), rec.Body.String())
		})
	}
}

func Test_server_tiles_passes(t *testing.T) {
	sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Key: "key"}}
	maker := &fakeTileMaker{content: []byte(tileContent)}
	handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, sources, maker)

	rec := serve(handler, setupRequest(t, http.MethodGet, tileTarget+"?search=words&filter[a][bbox]=0,0,1,1", "", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "items", sources.table)
	assert.Equal(t, "a", sources.field)
	assert.Equal(t, rightsOf(callerAdmin), sources.who)
	assert.Equal(t, url.Values{"search": {"words"}, "filter[a][bbox]": {"0,0,1,1"}}, sources.params)
	assert.Equal(t, "items", maker.layer.Table)
	assert.Equal(t, "a", maker.layer.Name)
	assert.Equal(t, 3857, maker.layer.SRID)
	assert.Equal(t, "key", maker.layer.Key)
	assert.Equal(t, tiles.Tile{Z: 3, X: 5, Y: 6}, maker.tile)
}

func Test_server_extent(t *testing.T) {
	box := &schema.Box{XMin: 1, YMin: 2, XMax: 3, YMax: 4}
	cases := []struct {
		name        string
		caller      auth.Caller
		sourcesErr  error
		count       int64
		box         *schema.Box
		bounds      *schema.Box
		boundsErr   error
		wantStatus  int
		wantBody    string
		wantBounded bool
	}{
		{name: "signed out", caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "not an administrator", caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a field not read", caller: callerAdmin, sourcesErr: store.ErrNotFound,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a refused parameter", caller: callerAdmin,
			sourcesErr: &store.InvalidError{Problems: []schema.Problem{{Path: "sort", Code: schema.CodeUnknown}}},
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"sort","code":"unknown"}]}}`},
		{name: "an unknown projection", caller: callerAdmin, count: 12, box: box, wantBounded: true,
			boundsErr:  &tiles.UnknownProjectionError{SRID: 1234},
			wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"unknown_srid","params":{"srid":1234}}`},
		{name: "the tiles unavailable", caller: callerAdmin, count: 12, box: box, wantBounded: true,
			boundsErr:  tiles.ErrUnavailable,
			wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
		{name: "the box in degrees", caller: callerAdmin, count: 12, box: box, wantBounded: true,
			bounds:     &schema.Box{XMin: -10, YMin: 40, XMax: 10, YMax: 50},
			wantStatus: http.StatusOK, wantBody: `{"bounds":[-10,40,10,50],"count":12}`},
		{name: "no geometry", caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: `{"bounds":null,"count":0}`},
		{name: "nothing converted", caller: callerAdmin, count: 12, box: box, wantBounded: true,
			wantStatus: http.StatusOK, wantBody: `{"bounds":null,"count":12}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Extent: setupExtent(c.count, c.box)}, err: c.sourcesErr}
			maker := &fakeTileMaker{bounds: c.bounds, boundsErr: c.boundsErr}
			handler := setupTileAPI(t, &fakeSignIn{caller: c.caller}, sources, maker)

			rec := serve(handler, setupRequest(t, http.MethodGet, extentTarget, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, c.wantBounded, maker.bounded)
		})
	}
}

func Test_server_extent_passes(t *testing.T) {
	box := &schema.Box{XMin: 1, YMin: 2, XMax: 3, YMax: 4}
	sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Extent: setupExtent(1, box)}}
	maker := &fakeTileMaker{bounds: &schema.Box{XMin: -10, YMin: 40, XMax: 10, YMax: 50}}
	handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, sources, maker)

	rec := serve(handler, setupRequest(t, http.MethodGet, extentTarget+"?search=words&filter[a][bbox]=0,0,1,1", "", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "items", sources.table)
	assert.Equal(t, "a", sources.field)
	assert.Equal(t, rightsOf(callerAdmin), sources.who)
	assert.Equal(t, url.Values{"search": {"words"}, "filter[a][bbox]": {"0,0,1,1"}}, sources.params)
	assert.Equal(t, 3857, maker.srid)
	assert.Equal(t, *box, maker.box)
}
