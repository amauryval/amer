//go:build authdemo

package amer_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/store"
)

const (
	startMigration = "20260101-000000_start.sql"
	notesTable     = `{"version":0,"fields":[{"name":"title","type":"text"}],"api":true}`
)

func setupDemoOptions(t *testing.T) amer.Options {
	t.Helper()
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	return options
}

func Test_App_Migrations_applied(t *testing.T) {
	options := setupDemoOptions(t)
	options.Migrations = fstest.MapFS{startMigration: {Data: fmt.Appendf(nil, createTable, "items")}}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, body := call(t, admin, http.MethodGet, base+"/api/migrations", "", "")

	require.Equal(t, http.StatusOK, status)
	var list store.MigrationList
	require.NoError(t, json.Unmarshal([]byte(body), &list))
	assert.True(t, list.Given)
	require.Len(t, list.Applied, 1)
	assert.Equal(t, startMigration, list.Applied[0].Name)
	assert.Equal(t, store.MigrationFromFile, list.Applied[0].Origin)
	assert.False(t, list.Applied[0].Missing)
	assert.NotContains(t, body, `"opened":null`)
	assert.Empty(t, titlesOf(t, app))
	require.NoError(t, stop())
}

func Test_App_Migrations_written(t *testing.T) {
	dir := t.TempDir()
	options := setupDemoOptions(t)
	options.WriteMigrations = dir
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, _ := call(t, admin, http.MethodPut, base+"/api/schema/tables/notes", "", notesTable)

	require.Equal(t, http.StatusOK, status)
	require.NoError(t, stop())
	written, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, written, 1)

	options = setupDemoOptions(t)
	options.Migrations = os.DirFS(dir)
	app, logs = setupApp(t, options)
	_, stop = startApp(t, app, logs)

	rows, err := app.Query(t.Context(), "SELECT title FROM notes")
	require.NoError(t, err)
	require.NoError(t, rows.Close())
	require.NoError(t, stop())
}
