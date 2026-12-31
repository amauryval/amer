package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

const (
	fileColumn     = "geom"
	fileTileTarget = "/api/files/a/tiles/geom/3/5/6"
	fileSetTarget  = "/api/files/a/tiles/geom"
	fileRowTarget  = "/api/files/a/rows/2"
	fileSetHead    = `{"tilejson":"3.0.0","tiles":["http://localhost/api/files/a/tiles/geom/{z}/{x}/{y}"],"minzoom":0,"maxzoom":22,"vector_layers":[{"id":"geom","fields":{}}],`
	notFoundBody   = `{"code":"not_found"}`
)

type fakeFileMaps struct {
	rows     []map[string]any
	tiled    datafile.Tiled
	tiledErr error
	calls    int
	column   string
	params   url.Values
}

func (f *fakeFileMaps) Row(_ context.Context, _ datafile.Source, rank int64) (map[string]any, error) {
	if rank < 1 || rank > int64(len(f.rows)) {
		return nil, store.ErrNotFound
	}
	return f.rows[rank-1], nil
}

func (f *fakeFileMaps) Tiled(_ context.Context, _ datafile.Source, column string, params url.Values) (datafile.Tiled, error) {
	f.calls++
	f.column, f.params = column, params
	return f.tiled, f.tiledErr
}

type fakeFileTurns struct{}

func (fakeFileTurns) Turn(context.Context, string) (func(), error) {
	return func() {}, nil
}

func setupFileMaps(properties []schema.TileProperty) *fakeFileMaps {
	return &fakeFileMaps{
		rows: []map[string]any{{"code": "1"}, {"code": "2"}},
		tiled: datafile.Tiled{Content: "c", Column: fileColumn, SRID: 3857, Properties: properties,
			Extent: setupExtent(12, &schema.Box{XMin: 1, YMin: 2, XMax: 3, YMax: 4})},
	}
}

func setupFileMaker(content []byte) *fakeTileMaker {
	return &fakeTileMaker{content: content, bounds: &schema.Box{XMin: -10, YMin: 40, XMax: 10, YMax: 50}}
}

func setupFileTiles(t *testing.T, signIn SignIn, files *fakeFiles, reader *fakeFileMaps, maker *fakeTileMaker) http.Handler {
	t.Helper()
	handler, _, _ := setupFileAPI(t, Config{SignIn: signIn, Files: files, FileMaps: reader, FileTurns: fakeFileTurns{},
		DataFiles: &fakeDataFiles{page: datafile.Page{Items: reader.rows}}, Tiles: maker})
	return handler
}

func setupTileTag(content string) string {
	sum := sha256.Sum256([]byte(content))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

func Test_server_fileTiles_private(t *testing.T) {
	cases := []struct {
		name   string
		target string
	}{
		{name: "a row", target: fileRowTarget},
		{name: "a tileset", target: fileSetTarget},
		{name: "a tile", target: fileTileTarget},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := &fakeFiles{findErr: store.ErrNotFound}
			reader := setupFileMaps(nil)
			maker := setupFileMaker([]byte(tileContent))
			handler := setupFileTiles(t, &fakeSignIn{caller: callerStranger}, files, reader, maker)

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.JSONEq(t, notFoundBody, rec.Body.String())
			assert.Equal(t, rightsOf(callerStranger), files.who)
			assert.Zero(t, reader.calls)
			assert.Zero(t, maker.calls)
		})
	}
}

func Test_server_fileTile_sharedThenPrivate(t *testing.T) {
	signIn := &fakeSignIn{caller: callerAdmin}
	files := &fakeFiles{found: setupFoundFile(false)}
	maker := setupFileMaker([]byte(tileContent))
	handler := setupFileTiles(t, signIn, files, setupFileMaps(nil), maker)
	first := serve(handler, setupRequest(t, http.MethodGet, fileTileTarget, "", nil))
	require.Equal(t, http.StatusOK, first.Code)

	signIn.caller, files.findErr = callerStranger, store.ErrNotFound
	rec := serve(handler, setupRequest(t, http.MethodGet, fileTileTarget, "", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, notFoundBody, rec.Body.String())
	assert.Equal(t, 1, maker.calls)
}

func Test_server_fileTiles_notFound(t *testing.T) {
	cases := []struct {
		name     string
		findErr  error
		tiledErr error
	}{
		{name: "an unknown file", findErr: store.ErrNotFound},
		{name: "a column unknown or not a geometry", tiledErr: store.ErrNotFound},
		{name: "a CSV, which has no geometry", tiledErr: store.ErrNotFound},
	}
	for _, c := range cases {
		for _, path := range []string{fileTileTarget, fileSetTarget} {
			t.Run(c.name+" "+path, func(t *testing.T) {
				files := &fakeFiles{found: setupFoundFile(false), findErr: c.findErr}
				reader := setupFileMaps(nil)
				reader.tiledErr = c.tiledErr
				handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, files, reader, setupFileMaker([]byte(tileContent)))

				rec := serve(handler, setupRequest(t, http.MethodGet, path, "", nil))

				assert.Equal(t, http.StatusNotFound, rec.Code)
				assert.JSONEq(t, notFoundBody, rec.Body.String())
			})
		}
	}
}

func Test_server_fileTile_answer(t *testing.T) {
	tag := setupTileTag(tileContent)
	cases := []struct {
		name        string
		content     []byte
		ifNoneMatch string
		wantStatus  int
		wantType    string
		wantETag    string
		wantBody    string
	}{
		{name: "the tile", content: []byte(tileContent), wantStatus: http.StatusOK, wantType: tileType, wantETag: tag,
			wantBody: tileContent},
		{name: "the tile held has not changed", content: []byte(tileContent), ifNoneMatch: tag,
			wantStatus: http.StatusNotModified, wantETag: tag},
		{name: "nothing in the tile", wantStatus: http.StatusNoContent},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			headers := map[string]string{}
			if c.ifNoneMatch != "" {
				headers["If-None-Match"] = c.ifNoneMatch
			}
			handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, &fakeFiles{found: setupFoundFile(false)},
				setupFileMaps(nil), &fakeTileMaker{content: c.content})

			rec := serve(handler, setupRequest(t, http.MethodGet, fileTileTarget, "", headers))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, "private, no-cache", rec.Header().Get("Cache-Control"))
			assert.Equal(t, c.wantType, rec.Header().Get("Content-Type"))
			assert.Equal(t, c.wantETag, rec.Header().Get("ETag"))
			assert.Equal(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_fileTile_passes(t *testing.T) {
	reader := setupFileMaps(nil)
	maker := setupFileMaker([]byte(tileContent))
	handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, &fakeFiles{found: setupFoundFile(false)}, reader, maker)

	rec := serve(handler, setupRequest(t, http.MethodGet, fileTileTarget+"?fields=b&filter[code]=1&as=admin", "", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, fileColumn, reader.column)
	assert.Equal(t, url.Values{"fields": {"b"}, "filter[code]": {"1"}}, reader.params)
	assert.Equal(t, fileColumn, maker.layer.Name)
	assert.Equal(t, tiles.Tile{Z: 3, X: 5, Y: 6}, maker.tile)
}

func Test_server_fileTileSet(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		properties []schema.TileProperty
		noGeometry bool
		wantBody   string
	}{
		{name: "the address with its query, the layer and the box", target: fileSetTarget + "?as=admin&fields=b&filter[code]=1",
			properties: []schema.TileProperty{{Name: "b", Type: schema.Integer}},
			wantBody: `{"tilejson":"3.0.0","tiles":["http://localhost/api/files/a/tiles/geom/{z}/{x}/{y}?as=admin&fields=b&filter%5Bcode%5D=1"],` +
				`"minzoom":0,"maxzoom":22,"vector_layers":[{"id":"geom","fields":{"b":"Number or String"}}],"bounds":[-10,40,10,50],"count":12}`},
		{name: "no geometry", target: fileSetTarget, noGeometry: true, wantBody: fileSetHead + `"count":0}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reader := setupFileMaps(c.properties)
			if c.noGeometry {
				reader.tiled.Extent = setupExtent(0, nil)
			}
			handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, &fakeFiles{found: setupFoundFile(false)},
				reader, setupFileMaker([]byte(tileContent)))

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			require.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_fileTiles_invalid(t *testing.T) {
	const fieldsUnknown = `{"path":"fields","code":"unknown"}`
	unknownAt := func(path string) error {
		return &store.InvalidError{Problems: []schema.Problem{{Path: path, Code: schema.CodeUnknown}}}
	}
	cases := []struct {
		name       string
		query      string
		properties []schema.TileProperty
		tiledErr   error
		wantBody   string
	}{
		{name: "fields naming row", query: "?fields=row", properties: []schema.TileProperty{{Name: "row", Type: schema.Integer}},
			wantBody: problemsBody(fieldsUnknown)},
		{name: "fields naming count", query: "?fields=count", properties: []schema.TileProperty{{Name: "count", Type: schema.Integer}},
			wantBody: problemsBody(fieldsUnknown)},
		{name: "fields naming _geom", query: "?fields=_geom", properties: []schema.TileProperty{{Name: "_geom", Type: schema.Text}},
			wantBody: problemsBody(fieldsUnknown)},
		{name: "fields differing by case only", query: "?fields=a,A",
			properties: []schema.TileProperty{{Name: "a", Type: schema.Text}, {Name: "A", Type: schema.Text}},
			wantBody:   problemsBody(fieldsUnknown)},
		{name: "fields naming an unknown column", query: "?fields=nope", tiledErr: unknownAt("fields"),
			wantBody: problemsBody(fieldsUnknown)},
		{name: "a sort", query: "?sort=code", tiledErr: unknownAt("sort"),
			wantBody: problemsBody(`{"path":"sort","code":"unknown"}`)},
		{name: "a limit", query: "?limit=5", tiledErr: unknownAt("limit"),
			wantBody: problemsBody(`{"path":"limit","code":"unknown"}`)},
		{name: "a cursor", query: "?cursor=c", tiledErr: unknownAt("cursor"),
			wantBody: problemsBody(`{"path":"cursor","code":"unknown"}`)},
	}
	for _, c := range cases {
		for _, path := range []string{fileTileTarget, fileSetTarget} {
			t.Run(c.name+" "+path, func(t *testing.T) {
				reader := setupFileMaps(c.properties)
				reader.tiledErr = c.tiledErr
				maker := setupFileMaker([]byte(tileContent))
				handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, &fakeFiles{found: setupFoundFile(false)}, reader, maker)

				rec := serve(handler, setupRequest(t, http.MethodGet, path+c.query, "", nil))

				assert.Equal(t, http.StatusBadRequest, rec.Code)
				assert.JSONEq(t, c.wantBody, rec.Body.String())
				assert.Zero(t, maker.calls)
			})
		}
	}
}

func Test_server_fileTiles_unknownSRID(t *testing.T) {
	for _, path := range []string{fileTileTarget, fileSetTarget} {
		t.Run(path, func(t *testing.T) {
			reader := setupFileMaps(nil)
			reader.tiledErr = &datafile.Failure{Code: datafile.CodeUnknownSRID}
			handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, &fakeFiles{found: setupFoundFile(false)},
				reader, setupFileMaker([]byte(tileContent)))

			rec := serve(handler, setupRequest(t, http.MethodGet, path, "", nil))

			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			assert.JSONEq(t, `{"code":"unknown_srid"}`, rec.Body.String())
		})
	}
}

func Test_server_fileRow(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{name: "the row asked", target: fileRowTarget, wantStatus: http.StatusOK, wantBody: `{"code":"2"}`},
		{name: "rank 0", target: "/api/files/a/rows/0", wantStatus: http.StatusNotFound, wantBody: notFoundBody},
		{name: "rank -1", target: "/api/files/a/rows/-1", wantStatus: http.StatusNotFound, wantBody: notFoundBody},
		{name: "rank not a number", target: "/api/files/a/rows/abc", wantStatus: http.StatusNotFound, wantBody: notFoundBody},
		{name: "past the end", target: "/api/files/a/rows/3", wantStatus: http.StatusNotFound, wantBody: notFoundBody},
		{name: "a limit", target: fileRowTarget + "?limit=1", wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"limit","code":"unknown"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, &fakeFiles{found: setupFoundFile(false)},
				setupFileMaps(nil), setupFileMaker([]byte(tileContent)))

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_fileRow_asRows(t *testing.T) {
	handler := setupFileTiles(t, &fakeSignIn{caller: callerAdmin}, &fakeFiles{found: setupFoundFile(false)},
		setupFileMaps(nil), setupFileMaker([]byte(tileContent)))

	list := serve(handler, setupRequest(t, http.MethodGet, "/api/files/a/rows", "", nil))
	row := serve(handler, setupRequest(t, http.MethodGet, fileRowTarget, "", nil))

	require.Equal(t, http.StatusOK, list.Code)
	require.Equal(t, http.StatusOK, row.Code)
	var page struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal(list.Body.Bytes(), &page))
	var item map[string]any
	require.NoError(t, json.Unmarshal(row.Body.Bytes(), &item))
	assert.Equal(t, page.Items[1], item)
}
