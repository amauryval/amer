//go:build authdemo

package amer_test

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

const (
	exportPath  = "/api/table/items/export"
	exportTable = `{"fields":[{"name":"title","type":"text"},{"name":"note","type":"text"},` +
		`{"name":"n","type":"integer"},{"name":"d","type":"decimal"},{"name":"ok","type":"boolean"},` +
		`{"name":"day","type":"date"},{"name":"seen","type":"instant"},` +
		`{"name":"place","type":"geometry","shape":"point","srid":2154}],` +
		`"api":true,"public":{"fields":["title","n"],"where":{"title":"open"}}}`
	exportNotesTable = `{"fields":[{"name":"title","type":"text"}],"api":true}`
	openRecord       = `{"title":"open","note":"hidden","n":1}`
	closedRecord     = `{"title":"closed","note":"hidden","n":2}`
	placedRecord     = `{"title":"Été café","note":"","n":3,"d":2.5,"ok":true,"day":"2026-01-02",` +
		`"seen":"2026-01-02T03:04:05Z","place":{"type":"Point","coordinates":[652000,6862000]}}`
)

type problemLine struct {
	Path string `json:"path"`
	Code string `json:"code"`
}

type problemAnswer struct {
	Code   string `json:"code"`
	Params struct {
		Problems []problemLine `json:"problems"`
	} `json:"params"`
}

func setupExportApp(t *testing.T) (string, string, func() error) {
	t.Helper()
	options := setupFileTilesOptions(t)
	setupChanges(t, options, setupPut(t, "items", exportTable), setupPut(t, "notes", exportNotesTable))
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	return base, options.WorkDir, stop
}

func setupExportRecords(t *testing.T, base string, admin *http.Client) {
	t.Helper()
	for _, values := range []string{openRecord, closedRecord, placedRecord} {
		setupItem(t, base, admin, values)
	}
}

func fetchExport(t *testing.T, client *http.Client, target string) string {
	t.Helper()
	status, body := call(t, client, http.MethodGet, target, "", "")
	require.Equal(t, http.StatusOK, status)
	return body
}

func problemOf(t *testing.T, client *http.Client, target string) (int, problemAnswer) {
	t.Helper()
	status, body := call(t, client, http.MethodGet, target, "", "")
	var answer problemAnswer
	if status >= http.StatusBadRequest {
		require.NoError(t, json.Unmarshal([]byte(body), &answer))
	}
	return status, answer
}

func csvRecords(t *testing.T, body string) [][]string {
	t.Helper()
	records, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(body, "\ufeff"))).ReadAll()
	require.NoError(t, err)
	return records
}

func setupParquet(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "items.parquet")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func assertNoExportLeft(t *testing.T, workDir string) {
	t.Helper()
	var left []string
	require.NoError(t, filepath.WalkDir(workDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == "rows.parquet" || strings.HasPrefix(entry.Name(), "parquet-") {
			left = append(left, path)
		}
		return nil
	}))
	assert.Empty(t, left)
}

func Test_App_Export_rights(t *testing.T) {
	base, _, stop := setupExportApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	visitor := setupBrowser(t)
	setupExportRecords(t, base, admin)
	target := base + exportPath + "?format=csv"

	visitors := fetchExport(t, visitor, target)
	records := csvRecords(t, visitors)
	require.Len(t, records, 2)
	assert.Contains(t, records[0], "title")
	assert.NotContains(t, records[0], "note")
	assert.Equal(t, "open", records[1][slices.Index(records[0], "title")])

	administrator := csvRecords(t, fetchExport(t, admin, target))
	assert.Contains(t, administrator[0], "note")
	assert.Len(t, administrator, 4)

	assert.Equal(t, visitors, fetchExport(t, admin, target+"&as=visitor"))

	wantProblems := []problemLine{{Path: "fields", Code: schema.CodeUnknown}}
	for _, query := range []string{"&fields=note", "&fields=nosuch"} {
		status, answer := problemOf(t, visitor, target+query)
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Equal(t, "invalid", answer.Code)
		assert.Equal(t, wantProblems, answer.Params.Problems)
	}

	require.NoError(t, stop())
}

func Test_App_Export_refused(t *testing.T) {
	base, _, stop := setupExportApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	setupExportRecords(t, base, admin)
	cases := []struct {
		name   string
		target string
		want   []problemLine
	}{
		{name: "no format", target: exportPath,
			want: []problemLine{{Path: "format", Code: schema.CodeRequired}}},
		{name: "a format not served", target: exportPath + "?format=xlsx",
			want: []problemLine{{Path: "format", Code: schema.CodeValues}}},
		{name: "a separator not served", target: exportPath + "?format=csv&separator=pipe",
			want: []problemLine{{Path: "separator", Code: schema.CodeValues}}},
		{name: "a separator with GeoJSON", target: exportPath + "?format=geojson&separator=comma",
			want: []problemLine{{Path: "separator", Code: schema.CodeUnknown}}},
		{name: "a limit", target: exportPath + "?format=csv&limit=1",
			want: []problemLine{{Path: "limit", Code: schema.CodeUnknown}}},
		{name: "GeoJSON of a table without geometry", target: "/api/table/notes/export?format=geojson",
			want: []problemLine{{Path: "format", Code: schema.CodeValues}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, answer := problemOf(t, admin, base+c.target)
			assert.Equal(t, http.StatusBadRequest, status)
			assert.Equal(t, "invalid", answer.Code)
			assert.Equal(t, c.want, answer.Params.Problems)
		})
	}

	require.NoError(t, stop())
}

func Test_App_Export_parquetRoundTrip(t *testing.T) {
	base, workDir, stop := setupExportApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	setupExportRecords(t, base, admin)
	content := fetchExport(t, admin, base+exportPath+"?format=parquet&fields=title,n,d,ok,day,seen,place")
	path := setupParquet(t, content)
	db := setupSpatial(t, workDir)

	described, err := db.Query("SELECT column_name, column_type FROM (DESCRIBE SELECT * FROM read_parquet('" + path + "'))")
	require.NoError(t, err)
	var columns []string
	for described.Next() {
		var name, kind string
		require.NoError(t, described.Scan(&name, &kind))
		columns = append(columns, name+" "+kind)
	}
	require.NoError(t, described.Err())
	require.NoError(t, described.Close())
	assert.Equal(t, []string{"title VARCHAR", "n BIGINT", "d DOUBLE", "ok BOOLEAN", "day DATE",
		"seen TIMESTAMP WITH TIME ZONE", "place GEOMETRY('EPSG:2154')"}, columns)

	var (
		title      string
		n          int64
		d          float64
		ok         bool
		day, seen  time.Time
		x, y       float64
		noPosition sql.NullFloat64
	)
	require.NoError(t, db.QueryRow("SELECT title, n, d, ok, day, seen, ST_X(place), ST_Y(place) FROM read_parquet('"+
		path+"') WHERE n = 3").Scan(&title, &n, &d, &ok, &day, &seen, &x, &y))
	assert.Equal(t, "Été café", title)
	assert.Equal(t, int64(3), n)
	assert.Equal(t, 2.5, d)
	assert.True(t, ok)
	assert.True(t, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC).Equal(day))
	assert.True(t, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).Equal(seen))
	assert.Equal(t, 652000.0, x)
	assert.Equal(t, 6862000.0, y)

	require.NoError(t, db.QueryRow("SELECT ST_X(place) FROM read_parquet('"+path+"') WHERE n = 1").Scan(&noPosition))
	assert.False(t, noPosition.Valid)

	assertNoExportLeft(t, workDir)
	require.NoError(t, stop())
}

func Test_App_Export_parquetSRID(t *testing.T) {
	base, workDir, stop := setupExportApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	setupExportRecords(t, base, admin)
	content := fetchExport(t, admin, base+exportPath+"?format=parquet&fields=place&srid=4326")
	path := setupParquet(t, content)
	db := setupSpatial(t, workDir)

	var x, y, wantX, wantY float64
	require.NoError(t, db.QueryRow("SELECT ST_X(place), ST_Y(place) FROM read_parquet('"+path+
		"') WHERE place IS NOT NULL").Scan(&x, &y))
	require.NoError(t, db.QueryRow("SELECT ST_X(g), ST_Y(g) FROM (SELECT ST_Transform(ST_Point(652000, 6862000), "+
		"'EPSG:2154', 'EPSG:4326', true) AS g)").Scan(&wantX, &wantY))
	assert.InDelta(t, wantX, x, 1e-6)
	assert.InDelta(t, wantY, y, 1e-6)

	assertNoExportLeft(t, workDir)
	require.NoError(t, stop())
}
