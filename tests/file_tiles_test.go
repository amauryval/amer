//go:build authdemo

package amer_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

const (
	placesQuery = `SELECT name, ST_Point(x, y) AS geom FROM (VALUES ('a', 2.0, 48.0), ('b', 3.0, 49.0), ('c', 2.5, 48.5)) AS t(name, x, y)`
	tileSetPath = "/tiles/geom"
	tilePath    = "/tiles/geom/0/0/0"
	rowsPath    = "/rows"
	rowPath     = "/rows/1"
	asAdmin     = "?as=admin"
	asVisitor   = "?as=visitor"
)

func setupFileTilesOptions(t *testing.T) amer.Options {
	t.Helper()
	options := setupDemoOptions(t)
	setupDuckDB(t, options.WorkDir)
	return options
}

func setupFileTilesApp(t *testing.T, options amer.Options) (string, func() error) {
	t.Helper()
	setupChanges(t, options, setupPut(t, "items",
		`{"fields":[{"name":"title","type":"text"},{"name":"cover","type":"file"}],"api":true,`+
			`"public":{"fields":["title","cover"],"where":{"title":"open"}}}`))
	app, logs := setupApp(t, options)
	return startApp(t, app, logs)
}

func setupSpatial(t *testing.T, workDir string) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", "")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	for _, query := range []string{
		"SET extension_directory = '" + filepath.Join(workDir, "duckdb", "extensions") + "'",
		"INSTALL spatial",
		"LOAD spatial",
	} {
		_, err := db.Exec(query)
		require.NoError(t, err)
	}
	return db
}

func setupPlaces(t *testing.T, workDir string) string {
	t.Helper()
	db := setupSpatial(t, workDir)
	path := filepath.Join(t.TempDir(), "places.parquet")
	_, err := db.Exec("COPY (" + placesQuery + ") TO '" + path + "' (FORMAT parquet)")
	require.NoError(t, err)
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(content)
}

func sendPlaces(t *testing.T, admin *http.Client, base, workDir string) string {
	t.Helper()
	status, body := call(t, admin, http.MethodPost, base+"/api/files?name=places.parquet", "", setupPlaces(t, workDir))
	require.Equal(t, http.StatusCreated, status)
	return fileIDOf(t, body)
}

func fetch(t *testing.T, client *http.Client, target string, header map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	require.NoError(t, err)
	for key, value := range header {
		req.Header.Set(key, value)
	}
	return roundTrip(t, client, req)
}

func fileTargets(file string) []string {
	return []string{file + tileSetPath, file + tilePath, file + rowPath}
}

func answerOf(t *testing.T, client *http.Client, target string) (int, string) {
	t.Helper()
	status, body := call(t, client, http.MethodGet, target, "", "")
	var problem struct {
		Code string `json:"code"`
	}
	if status >= http.StatusBadRequest {
		require.NoError(t, json.Unmarshal([]byte(body), &problem))
	}
	return status, problem.Code
}

func warmTiles(t *testing.T, admin *http.Client, file string) string {
	t.Helper()
	for _, target := range fileTargets(file) {
		status, _ := call(t, admin, http.MethodGet, target, "", "")
		require.Equal(t, http.StatusOK, status)
	}
	resp, _ := fetch(t, admin, file+tilePath, nil)
	etag := resp.Header.Get("ETag")
	require.NotEmpty(t, etag)
	return etag
}

func Test_App_FileTiles_administrator(t *testing.T) {
	options := setupFileTilesOptions(t)
	base, stop := setupFileTilesApp(t, options)
	admin := setupDemoAs(t, base, "demo-admin")
	file := base + "/api/files/" + sendPlaces(t, admin, base, options.WorkDir)

	status, body := call(t, admin, http.MethodGet, file+tileSetPath, "", "")
	require.Equal(t, http.StatusOK, status)
	var set struct {
		Count  int
		Bounds []float64
	}
	require.NoError(t, json.Unmarshal([]byte(body), &set))
	assert.Equal(t, 3, set.Count)
	assert.Equal(t, []float64{2, 48, 3, 49}, set.Bounds)

	resp, content := fetch(t, admin, file+tilePath, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotEmpty(t, content)

	status, rows := call(t, admin, http.MethodGet, file+rowsPath, "", "")
	require.Equal(t, http.StatusOK, status)
	status, row := call(t, admin, http.MethodGet, file+rowPath, "", "")
	require.Equal(t, http.StatusOK, status)
	var page struct{ Items []map[string]any }
	require.NoError(t, json.Unmarshal([]byte(rows), &page))
	require.NotEmpty(t, page.Items)
	var first map[string]any
	require.NoError(t, json.Unmarshal([]byte(row), &first))
	assert.Equal(t, page.Items[0], first)
	assert.Equal(t, "a", first["name"])

	require.NoError(t, stop())
}

func Test_App_FileTiles_private(t *testing.T) {
	options := setupFileTilesOptions(t)
	base, stop := setupFileTilesApp(t, options)
	admin := setupDemoAs(t, base, "demo-admin")
	visitor := setupBrowser(t)
	file := base + "/api/files/" + sendPlaces(t, admin, base, options.WorkDir)
	etag := warmTiles(t, admin, file)

	for _, target := range fileTargets(file) {
		status, code := answerOf(t, visitor, target)
		assert.Equal(t, http.StatusNotFound, status)
		assert.Equal(t, "not_found", code)
	}

	resp, _ := fetch(t, visitor, file+tilePath, map[string]string{"If-None-Match": etag})
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	wantStatus, wantCode := answerOf(t, visitor, file+rowsPath+asAdmin)
	assert.GreaterOrEqual(t, wantStatus, http.StatusBadRequest)
	for _, target := range fileTargets(file) {
		status, code := answerOf(t, visitor, target+asAdmin)
		assert.Equal(t, wantStatus, status)
		assert.Equal(t, wantCode, code)
	}

	require.NoError(t, stop())
}

func Test_App_FileTiles_asVisitor(t *testing.T) {
	options := setupFileTilesOptions(t)
	base, stop := setupFileTilesApp(t, options)
	admin := setupDemoAs(t, base, "demo-admin")
	visitor := setupBrowser(t)
	file := base + "/api/files/" + sendPlaces(t, admin, base, options.WorkDir)
	warmTiles(t, admin, file)

	for _, target := range fileTargets(file) {
		wantStatus, wantCode := answerOf(t, visitor, target)
		assert.Equal(t, http.StatusNotFound, wantStatus)
		status, code := answerOf(t, admin, target+asVisitor)
		assert.Equal(t, wantStatus, status)
		assert.Equal(t, wantCode, code)
	}

	require.NoError(t, stop())
}

func Test_App_FileTiles_opened(t *testing.T) {
	cases := []struct {
		name   string
		record bool
		body   string
	}{
		{name: "the file made private", body: `{"private":true,"_version":1}`},
		{name: "the record closed", record: true, body: `{"title":"closed","_version":1}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupFileTilesOptions(t)
			base, stop := setupFileTilesApp(t, options)
			admin := setupDemoAs(t, base, "demo-admin")
			visitor := setupBrowser(t)
			id := sendPlaces(t, admin, base, options.WorkDir)
			file := base + "/api/files/" + id
			record := base + "/api/table/items/" + setupItem(t, base, admin, `{"title":"open","cover":"`+id+`"}`)
			etag := warmTiles(t, admin, file)

			for _, target := range fileTargets(file) {
				status, _ := call(t, visitor, http.MethodGet, target, "", "")
				assert.Equal(t, http.StatusOK, status)
			}

			changed := file
			if c.record {
				changed = record
			}
			status, _ := call(t, admin, http.MethodPatch, changed, "", c.body)
			require.Equal(t, http.StatusOK, status)

			for _, target := range fileTargets(file) {
				status, code := answerOf(t, visitor, target)
				assert.Equal(t, http.StatusNotFound, status)
				assert.Equal(t, "not_found", code)
			}
			resp, _ := fetch(t, visitor, file+tilePath, map[string]string{"If-None-Match": etag})
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)

			require.NoError(t, stop())
		})
	}
}
