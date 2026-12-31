package geofile

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	maxRead = 1 << 30

	roadsGeoJSON = `{"type":"FeatureCollection","features":[` +
		`{"type":"Feature","properties":{"name":"a","n":1},"geometry":{"type":"Point","coordinates":[2.35,48.85]}},` +
		`{"type":"Feature","properties":{"name":"b","n":2},"geometry":{"type":"Point","coordinates":[3.5,45.25]}}]}`
	roadsKML = `<kml><Document><Folder><name>roads</name>` +
		`<Placemark><name>a</name><description>first</description><Point><coordinates>2.35,48.85</coordinates></Point></Placemark>` +
		`<Placemark><name>b</name><description>second</description><Point><coordinates>3.5,45.25</coordinates></Point></Placemark>` +
		`</Folder></Document></kml>`
	roadsRows = "SELECT 1 AS id, 'café' AS name, ST_Point(2.35, 48.85) AS geom " +
		"UNION ALL SELECT 2, 'b', ST_Point(3.5, 45.25)"
	pointA = `{"type":"Point","coordinates":[2.35,48.85]}`
	pointB = `{"type":"Point","coordinates":[3.5,45.25]}`
)

type sourceMaker func(t *testing.T, contents *files.Dir) datafile.Source

func setupDuckDir() string {
	if dir := os.Getenv("AMER_DUCKDB_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(os.TempDir(), "amer-duckdb")
}

func setupLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func setupRoom(refused error) datafile.Room {
	return func(int64) (func(), error) {
		if refused != nil {
			return nil, refused
		}
		return func() {}, nil
	}
}

func setupContents(t *testing.T) *files.Dir {
	t.Helper()
	dir, err := files.Open(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, dir.Close()) })
	return dir
}

func setupReader(t *testing.T, contents *files.Dir) *Reader {
	t.Helper()
	return setupReaderWith(t, contents, setupRoom(nil), maxRead)
}

func setupReaderWith(t *testing.T, contents *files.Dir, room datafile.Room, maxBytes int64) *Reader {
	t.Helper()
	data := datafile.New(setupDuckDir(), contents, room, setupLogger())
	t.Cleanup(func() { require.NoError(t, data.Close()) })
	r, err := New(data, contents, room, func() int64 { return maxBytes }, setupLogger())
	require.NoError(t, err)
	return r
}

func setupFile(t *testing.T, contents *files.Dir, name string, content []byte) datafile.Source {
	t.Helper()
	data, err := contents.Keep(bytes.NewReader(content), name)
	require.NoError(t, err)
	return datafile.Source{Content: data.Content, Type: data.Type, Digest: data.Digest}
}

func setupGeoJSON(crs, features string) string {
	member := ""
	if crs != "" {
		member = `"crs":` + crs + `,`
	}
	return `{"type":"FeatureCollection",` + member + `"features":[` + features + `]}`
}

func setupZip(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		w, err := archive.Create(name)
		require.NoError(t, err)
		_, err = w.Write(entries[name])
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	return buf.Bytes()
}

func setupSpatialDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", "")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	for _, query := range []string{
		"SET extension_directory = " + duck.Literal(filepath.Join(setupDuckDir(), "extensions")),
		"INSTALL spatial",
		"LOAD spatial",
	} {
		_, err := db.Exec(query)
		require.NoError(t, err)
	}
	return db
}

func setupSpatialCopy(t *testing.T, name, query, driver string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	_, err := setupSpatialDB(t).Exec("COPY (" + query + ") TO " + duck.Literal(path) +
		" (FORMAT gdal, DRIVER " + duck.Literal(driver) + ", SRS 'EPSG:2154')")
	require.NoError(t, err)
	return path
}

func setupPackage(t *testing.T, query string) []byte {
	t.Helper()
	content, err := os.ReadFile(setupSpatialCopy(t, "roads.gpkg", query, "GPKG"))
	require.NoError(t, err)
	return content
}

func setupTwoTablePackage(t *testing.T) []byte {
	t.Helper()
	return execOn(t, setupSpatialCopy(t, "roads.gpkg", roadsRows, "GPKG"),
		"CREATE TABLE notes (id INTEGER PRIMARY KEY, label TEXT)",
		"INSERT INTO notes (id, label) VALUES (1, 'x')",
		"INSERT INTO gpkg_contents (table_name, data_type, identifier) VALUES ('notes', 'attributes', 'notes')")
}

func setupSQLite(t *testing.T) []byte {
	t.Helper()
	return execOn(t, filepath.Join(t.TempDir(), "plain.db"), "CREATE TABLE notes (id INTEGER)")
}

func execOn(t *testing.T, path string, queries ...string) []byte {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	for _, query := range queries {
		_, err := db.Exec(query)
		require.NoError(t, err)
	}
	require.NoError(t, db.Close())
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return content
}

func setupShapeParts(t *testing.T, query string) map[string][]byte {
	t.Helper()
	path := setupSpatialCopy(t, "roads.shp", query, "ESRI Shapefile")
	matches, err := filepath.Glob(strings.TrimSuffix(path, ".shp") + ".*")
	require.NoError(t, err)
	parts := make(map[string][]byte, len(matches))
	for _, match := range matches {
		content, err := os.ReadFile(match)
		require.NoError(t, err)
		parts[filepath.Ext(match)] = content
	}
	return parts
}

func shapeEntries(name string, parts map[string][]byte, caseOf func(string) string) map[string][]byte {
	entries := make(map[string][]byte, len(parts))
	for ext, content := range parts {
		entries[name+caseOf(ext)] = content
	}
	return entries
}

func geoJSONSource(t *testing.T, contents *files.Dir) datafile.Source {
	t.Helper()
	return setupFile(t, contents, "roads.geojson", []byte(roadsGeoJSON))
}

func kmlSource(t *testing.T, contents *files.Dir) datafile.Source {
	t.Helper()
	return setupFile(t, contents, "roads.kml", []byte(roadsKML))
}

func geoPackageSource(t *testing.T, contents *files.Dir) datafile.Source {
	t.Helper()
	return setupFile(t, contents, "roads.gpkg", setupPackage(t, roadsRows))
}

func twoTablesSource(t *testing.T, contents *files.Dir) datafile.Source {
	t.Helper()
	return setupFile(t, contents, "roads.gpkg", setupTwoTablePackage(t))
}

func shapefileSource(t *testing.T, contents *files.Dir) datafile.Source {
	t.Helper()
	entries := shapeEntries("roads", setupShapeParts(t, roadsRows), strings.ToLower)
	return setupFile(t, contents, "roads.zip", setupZip(t, entries))
}

func csvSource(t *testing.T, contents *files.Dir) datafile.Source {
	t.Helper()
	return setupFile(t, contents, "data.csv", []byte("n\n1\n"))
}

func setupWanted(t *testing.T, r *Reader, src datafile.Source) []datafile.Wanted {
	t.Helper()
	table, err := r.Columns(t.Context(), src, nil)
	require.NoError(t, err)
	wanted := make([]datafile.Wanted, len(table.Columns))
	for i, column := range table.Columns {
		wanted[i] = datafile.Wanted{Column: column.Name, Type: column.Type}
	}
	return wanted
}

func streamOf(t *testing.T, r *Reader, src datafile.Source, wanted []datafile.Wanted) ([]int64, [][]any) {
	t.Helper()
	var ranks []int64
	var rows [][]any
	err := r.Stream(t.Context(), src, wanted, func(rank int64, values []any) error {
		ranks = append(ranks, rank)
		rows = append(rows, values)
		return nil
	})
	require.NoError(t, err)
	return ranks, rows
}

func layersJSON(t *testing.T, r *Reader, src datafile.Source) string {
	t.Helper()
	found, err := r.Layers(t.Context(), src)
	require.NoError(t, err)
	raw, err := json.Marshal(found)
	require.NoError(t, err)
	return string(raw)
}

func namesOf(file File) []string {
	names := make([]string, len(file.Layers))
	for i, layer := range file.Layers {
		names[i] = layer.Name
	}
	return names
}

func failureOf(t *testing.T, err error) *datafile.Failure {
	t.Helper()
	var failure *datafile.Failure
	require.ErrorAs(t, err, &failure)
	return failure
}

func problemsOf(t *testing.T, err error) []schema.Problem {
	t.Helper()
	var invalid *store.InvalidError
	require.ErrorAs(t, err, &invalid)
	return invalid.Problems
}

func requireWorkEmpty(t *testing.T, contents *files.Dir) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(contents.Cache(), importDirectory))
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	require.NoError(t, err)
	assert.Empty(t, entries)
}

const (
	epsgCRS = `{"type":"name","properties":{"name":"urn:ogc:def:crs:EPSG::2154"}}`
	linkCRS = `{"type":"link","properties":{"href":"http://example.com/crs.json","type":"proj4"}}`
	urlCRS  = `{"type":"url","properties":{"href":"http://example.com/crs.json"}}`
	oneN    = `{"type":"Feature","properties":{"n":1},"geometry":null}`
)

const (
	placemarkOpen  = `<kml><Document><Placemark><name>a</name>`
	placemarkClose = `</Placemark></Document></kml>`
	pointKML       = `<Point><coordinates>2.35,48.85</coordinates></Point>`
	pointKMLb      = `<Point><coordinates>3.5,45.25</coordinates></Point>`
	lineKML        = `<LineString><coordinates>2.35,48.85 3.5,45.25</coordinates></LineString>`
	holedKML       = `<Polygon><outerBoundaryIs><LinearRing><coordinates>0,0 4,0 4,4 0,4 0,0</coordinates></LinearRing></outerBoundaryIs>` +
		`<innerBoundaryIs><LinearRing><coordinates>1,1 2,1 2,2 1,2 1,1</coordinates></LinearRing></innerBoundaryIs></Polygon>`
	squareKML  = `<Polygon><outerBoundaryIs><LinearRing><coordinates>0,0 1,0 1,1 0,0</coordinates></LinearRing></outerBoundaryIs></Polygon>`
	squareKMLb = `<Polygon><outerBoundaryIs><LinearRing><coordinates>5,5 6,5 6,6 5,5</coordinates></LinearRing></outerBoundaryIs></Polygon>`
)

const typedRows = "SELECT 1 AS id, true AS flag, 1.5::DOUBLE AS amount, DATE '2024-01-02' AS day, " +
	"TIMESTAMP '2024-01-02 03:04:05' AS moment, ST_Point(2.35, 48.85) AS geom " +
	"UNION ALL SELECT 2, NULL::BOOLEAN, NULL::DOUBLE, NULL::DATE, NULL::TIMESTAMP, NULL::GEOMETRY"

func cpgZip(t *testing.T, cpg string) []byte {
	t.Helper()
	parts := setupShapeParts(t, roadsRows)
	parts[".cpg"] = []byte(cpg)
	parts[".dbf"] = bytes.ReplaceAll(parts[".dbf"], []byte("\xc3\xa9"), []byte("\xe9 "))
	return setupZip(t, shapeEntries("roads", parts, strings.ToLower))
}
