package datafile

import (
	"bytes"
	"database/sql"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func setupDuckDir() string {
	if dir := os.Getenv("AMER_DUCKDB_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(os.TempDir(), "amer-duckdb")
}

func setupLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func setupRoom(int64) (func(), error) {
	return func() {}, nil
}

func setupContents(t *testing.T) *files.Dir {
	t.Helper()
	dir, err := files.Open(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, dir.Close()) })
	return dir
}

func setupReader(t *testing.T, contents Contents) *Reader {
	t.Helper()
	r := New(setupDuckDir(), contents, setupRoom, setupLogger())
	t.Cleanup(func() { require.NoError(t, r.Close()) })
	return r
}

func setupFile(t *testing.T, contents *files.Dir, name string, content []byte) Source {
	t.Helper()
	data, err := contents.Keep(bytes.NewReader(content), name)
	require.NoError(t, err)
	return Source{Content: data.Content, Type: data.Type, Digest: data.Digest}
}

func setupCSV(t *testing.T, contents *files.Dir, text string) Source {
	t.Helper()
	return setupFile(t, contents, "data.csv", []byte(text))
}

func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", "")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func setupSpatialDB(t *testing.T) *sql.DB {
	t.Helper()
	db := setupDB(t)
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

func setupCopy(t *testing.T, contents *files.Dir, db *sql.DB, name, query string) Source {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	_, err := db.Exec("COPY (" + query + ") TO " + duck.Literal(path) + " (FORMAT parquet)")
	require.NoError(t, err)
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return setupFile(t, contents, name, content)
}

func setupParquet(t *testing.T, contents *files.Dir, query string) Source {
	t.Helper()
	return setupCopy(t, contents, setupDB(t), "data.parquet", query)
}

func setupGeoParquet(t *testing.T, contents *files.Dir, query string) Source {
	t.Helper()
	return setupCopy(t, contents, setupSpatialDB(t), "places.parquet", query)
}

func setupTable(t *testing.T, r *Reader, src Source, tried map[string]schema.Type) Table {
	t.Helper()
	table, err := r.Columns(t.Context(), src, tried)
	require.NoError(t, err)
	return table
}

func setupPage(t *testing.T, r *Reader, src Source, params url.Values) Page {
	t.Helper()
	page, err := r.Rows(t.Context(), src, params)
	require.NoError(t, err)
	return page
}

func servedOf(page Page, name string) []any {
	values := make([]any, len(page.Items))
	for i, item := range page.Items {
		values[i] = item[name]
	}
	return values
}

func problemsOf(t *testing.T, err error) []schema.Problem {
	t.Helper()
	var invalid *store.InvalidError
	require.ErrorAs(t, err, &invalid)
	return invalid.Problems
}

func failureOf(t *testing.T, err error) *Failure {
	t.Helper()
	var failure *Failure
	require.ErrorAs(t, err, &failure)
	return failure
}
