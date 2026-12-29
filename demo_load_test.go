//go:build authdemo

package amer_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_App_Demo(t *testing.T) {
	options := setupDemoOptions(t)
	options.Demo = true
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")

	status, books := call(t, admin, http.MethodGet, base+"/api/table/livres", "", "")
	require.Equal(t, http.StatusOK, status)
	status, visitor := call(t, http.DefaultClient, http.MethodGet, base+"/api/table/livres", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.NotContains(t, visitor, "note_interne")
	status, _ = call(t, http.DefaultClient, http.MethodGet, base+"/api/table/lecteurs", "", "")
	assert.Equal(t, http.StatusNotFound, status)
	require.NoError(t, stop())
	assert.Contains(t, logs.String(), "The demonstration is loaded")

	again, logs := setupApp(t, options)
	base, stop = startApp(t, again, logs)
	admin = setupDemoAs(t, base, "demo-admin")
	status, second := call(t, admin, http.MethodGet, base+"/api/table/livres", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, books, second)
	assert.Contains(t, logs.String(), "already has tables")
	require.NoError(t, stop())
}

func Test_App_Demo_refused(t *testing.T) {
	cases := []struct {
		name       string
		migrations bool
		write      bool
	}{
		{name: "beside migrations", migrations: true},
		{name: "beside written migrations", write: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupDemoOptions(t)
			options.Demo = true
			if c.migrations {
				options.Migrations = setupMigrations("items")
			}
			if c.write {
				options.WriteMigrations = t.TempDir()
			}
			app, _ := setupApp(t, options)

			assert.ErrorContains(t, app.Run(t.Context()), "migrations")
		})
	}
}
