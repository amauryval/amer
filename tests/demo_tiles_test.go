//go:build authdemo

package amer_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupDuckDB(t *testing.T, workDir string) {
	t.Helper()
	shared := os.Getenv("AMER_DUCKDB_DIR")
	if shared == "" {
		shared = filepath.Join(os.TempDir(), "amer-duckdb")
	}
	extensions := filepath.Join(shared, "extensions")
	if _, err := os.Stat(extensions); err != nil {
		return
	}
	require.NoError(t, os.MkdirAll(filepath.Join(workDir, "duckdb"), 0o755))
	require.NoError(t, os.Symlink(extensions, filepath.Join(workDir, "duckdb", "extensions")))
}

func Test_App_Demo_tiles(t *testing.T) {
	options := setupDemoOptions(t)
	options.Demo = true
	setupDuckDB(t, options.WorkDir)
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")
	tile := base + "/api/table/bibliotheques/tiles/emplacement/0/0/0"

	status, content := call(t, admin, http.MethodGet, tile, "", "")
	require.Equal(t, http.StatusOK, status)
	assert.NotEmpty(t, content)

	status, _ = call(t, admin, http.MethodPost, base+"/api/table/bibliotheques", "",
		`{"nom":"Nouvelle","emplacement":{"type":"Point","coordinates":[2.35,48.85]}}`)
	require.Equal(t, http.StatusCreated, status)

	status, content = call(t, admin, http.MethodGet, tile, "", "")
	require.Equal(t, http.StatusOK, status)
	assert.NotEmpty(t, content)
	require.NoError(t, stop())
}
