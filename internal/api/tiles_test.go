package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	tileSetHead  = `{"tilejson":"3.0.0","tiles":["http://localhost/api/table/items/tiles/a/{z}/{x}/{y}"],"minzoom":0,"maxzoom":22,"vector_layers":[{"id":"a","fields":{}}],`
)

var callerUser = auth.Caller{Kind: auth.SignedIn, ID: "42"}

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
	moved      int
	calls      int
}

func (f *fakeTileMaker) Make(_ context.Context, layer tiles.Layer, tile tiles.Tile) ([]byte, error) {
	f.layer, f.tile = layer, tile
	f.calls++
	if f.calls <= f.moved {
		return nil, store.ErrSchemaMoved
	}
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

func setupMovingExtent(moves int, calls *int, count int64, box *schema.Box) func(context.Context) (int64, *schema.Box, error) {
	return func(context.Context) (int64, *schema.Box, error) {
		*calls++
		if *calls <= moves {
			return 0, nil, store.ErrSchemaMoved
		}
		return count, box, nil
	}
}

func Test_server_tiles(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		caller     auth.Caller
		sourcesErr error
		properties []schema.TileProperty
		makerErr   error
		wantStatus int
		wantBody   string
	}{
		{name: "signed out as a user", target: tileTarget + "?as=user", caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "not an administrator as one", target: tileTarget + "?as=admin", caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "an unknown as", target: tileTarget + "?as=nobody", caller: callerAdmin,
			sourcesErr: &store.InvalidError{Problems: []schema.Problem{{Path: "as", Code: schema.CodeUnknown}}},
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
		{name: "a count field asked", target: tileTarget + "?fields=count", caller: callerAdmin,
			properties: []schema.TileProperty{{Name: tiles.MergedProperty, Type: schema.Integer}},
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"fields","code":"unknown"}`)},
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
		{name: "a table not open to a visitor", target: tileTarget, caller: callerVisitor, sourcesErr: store.ErrNotFound,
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
			sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Properties: c.properties}, err: c.sourcesErr}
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
		caller     auth.Caller
		content    []byte
		wantStatus int
		wantType   string
	}{
		{name: "the first tile", target: "/api/table/items/tiles/a/0/0/0", caller: callerAdmin, content: []byte(tileContent),
			wantStatus: http.StatusOK, wantType: tileType},
		{name: "the deepest zoom", target: "/api/table/items/tiles/a/22/0/0", caller: callerAdmin, content: []byte(tileContent),
			wantStatus: http.StatusOK, wantType: tileType},
		{name: "the last tile of its zoom", target: "/api/table/items/tiles/a/2/3/3", caller: callerAdmin, content: []byte(tileContent),
			wantStatus: http.StatusOK, wantType: tileType},
		{name: "a visitor reads a public table", target: tileTarget, caller: callerVisitor, content: []byte(tileContent),
			wantStatus: http.StatusOK, wantType: tileType},
		{name: "nothing in the tile", target: tileTarget, caller: callerAdmin, wantStatus: http.StatusNoContent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			maker := &fakeTileMaker{content: c.content}
			handler := setupTileAPI(t, &fakeSignIn{caller: c.caller}, &fakeTileSources{}, maker)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, "private, no-cache", rec.Header().Get("Cache-Control"))
			assert.Equal(t, c.wantType, rec.Header().Get("Content-Type"))
			assert.Equal(t, string(c.content), rec.Body.String())
		})
	}
}

func Test_server_tiles_passes(t *testing.T) {
	sources := &fakeTileSources{tiled: store.Tiled{Table: "items", Field: "a", SRID: 3857, Key: "key"}}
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
		{name: "a visitor reads a public table", caller: callerVisitor, count: 12, box: box, wantBounded: true,
			bounds:     &schema.Box{XMin: -10, YMin: 40, XMax: 10, YMax: 50},
			wantStatus: http.StatusOK, wantBody: tileSetHead + `"bounds":[-10,40,10,50],"count":12}`},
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
			wantStatus: http.StatusOK, wantBody: tileSetHead + `"bounds":[-10,40,10,50],"count":12}`},
		{name: "no geometry", caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: tileSetHead + `"count":0}`},
		{name: "nothing converted", caller: callerAdmin, count: 12, box: box, wantBounded: true,
			wantStatus: http.StatusOK, wantBody: tileSetHead + `"count":12}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Field: "a", Extent: setupExtent(c.count, c.box)}, err: c.sourcesErr}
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

func Test_server_extent_access(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		caller     auth.Caller
		sourcesErr error
		wantStatus int
		wantBody   string
	}{
		{name: "signed out as a user", target: extentTarget + "?as=user", caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "not an administrator as one", target: extentTarget + "?as=admin", caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a table not open to a visitor", target: extentTarget, caller: callerVisitor, sourcesErr: store.ErrNotFound,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "an unknown as", target: extentTarget + "?as=nobody", caller: callerAdmin,
			sourcesErr: &store.InvalidError{Problems: []schema.Problem{{Path: "as", Code: schema.CodeUnknown}}},
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Extent: setupExtent(0, nil)}, err: c.sourcesErr}
			handler := setupTileAPI(t, &fakeSignIn{caller: c.caller}, sources, &fakeTileMaker{})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_tiles_moved(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		moves      int
		cancelled  bool
		wantStatus int
		wantCalls  int
	}{
		{name: "moved while made, made again", target: tileTarget, moves: 2,
			wantStatus: http.StatusOK, wantCalls: 3},
		{name: "moved while counted, counted again", target: extentTarget, moves: 2,
			wantStatus: http.StatusOK, wantCalls: 3},
		{name: "given up while made again", target: tileTarget, moves: 5, cancelled: true, wantCalls: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			extents := 0
			maker := &fakeTileMaker{content: []byte(tileContent), moved: c.moves}
			sources := &fakeTileSources{tiled: store.Tiled{SRID: 3857, Extent: setupMovingExtent(c.moves, &extents, 12, nil)}}
			handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, sources, maker)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if c.cancelled {
				cancel()
			}

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil).WithContext(ctx))

			if c.wantStatus != 0 {
				assert.Equal(t, c.wantStatus, rec.Code)
			}
			assert.Equal(t, c.wantCalls, maker.calls+extents)
		})
	}
}

func Test_server_tiles_asker(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		wantCaller string
	}{
		{name: "a user", caller: callerUser, wantCaller: "user 42"},
		{name: "a visitor", caller: callerVisitor, wantCaller: "address 192.0.2.1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			maker := &fakeTileMaker{content: []byte(tileContent)}
			handler := setupTileAPI(t, &fakeSignIn{caller: c.caller}, &fakeTileSources{}, maker)

			rec := serve(handler, requestFrom(t, http.MethodGet, tileTarget, limitAddress))

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantCaller, maker.layer.Caller)
		})
	}
}

func Test_server_tiles_etag(t *testing.T) {
	sum := sha256.Sum256([]byte(tileContent))
	tag := `"` + hex.EncodeToString(sum[:]) + `"`
	cases := []struct {
		name        string
		method      string
		tagged      bool
		ifNoneMatch string
		content     []byte
		wantStatus  int
		wantETag    string
		wantBody    string
	}{
		{name: "the tile with its ETag", method: http.MethodGet, content: []byte(tileContent),
			wantStatus: http.StatusOK, wantETag: tag, wantBody: tileContent},
		{name: "the tile held has not changed", method: http.MethodGet, tagged: true, content: []byte(tileContent),
			wantStatus: http.StatusNotModified, wantETag: tag},
		{name: "the tile held has changed", method: http.MethodGet, ifNoneMatch: `"old"`, content: []byte(tileContent),
			wantStatus: http.StatusOK, wantETag: tag, wantBody: tileContent},
		{name: "a HEAD", method: http.MethodHead, content: []byte(tileContent),
			wantStatus: http.StatusOK, wantETag: tag},
		{name: "nothing in the tile", method: http.MethodGet, wantStatus: http.StatusNoContent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			headers := map[string]string{}
			if c.ifNoneMatch != "" {
				headers["If-None-Match"] = c.ifNoneMatch
			}
			if c.tagged {
				headers["If-None-Match"] = tag
			}
			maker := &fakeTileMaker{content: c.content}
			handler := setupTileAPI(t, &fakeSignIn{caller: callerAdmin}, &fakeTileSources{}, maker)

			rec := serve(handler, setupRequest(t, c.method, tileTarget, "", headers))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantETag, rec.Header().Get("ETag"))
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}
