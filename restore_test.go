package amer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/store"
)

func byName(name, _ string) string { return name }

func byPath(_, path string) string { return path }

func unknownName(_, _ string) string { return "missing" }

func titlesOf(t *testing.T, app *amer.App) []string {
	t.Helper()
	rows, err := app.Query(t.Context(), "SELECT title FROM items ORDER BY title")
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var titles []string
	for rows.Next() {
		var title string
		require.NoError(t, rows.Scan(&title))
		titles = append(titles, title)
	}
	require.NoError(t, rows.Err())
	return titles
}

func Test_App_Restore(t *testing.T) {
	cases := []struct {
		name    string
		running bool
		pick    func(name, path string) string
		wantErr error
	}{
		{name: "while the instance runs", running: true, pick: byName, wantErr: amer.ErrLocked},
		{name: "an unknown name", pick: unknownName, wantErr: amer.ErrNotFound},
		{name: "by name on a blank work directory", pick: byName},
		{name: "by path on a blank work directory", pick: byPath},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options, name, path := setupArchived(t)
			app, logs := setupApp(t, options)

			if c.running {
				_, stop := startApp(t, app, logs)
				assert.ErrorIs(t, app.Restore(t.Context(), c.pick(name, path)), c.wantErr)
				require.NoError(t, stop())
				return
			}
			require.NoError(t, os.Remove(filepath.Join(options.WorkDir, store.DatabaseFile)))
			err := app.Restore(t.Context(), c.pick(name, path))
			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)

			_, stop := startApp(t, app, logs)
			assert.Equal(t, []string{"a"}, titlesOf(t, app))
			require.NoError(t, stop())
		})
	}
}

func Test_App_Restore_migrationsRefused(t *testing.T) {
	options, name, _ := setupArchived(t)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "20260101-000000_items.sql"), fmt.Appendf(nil, createTable, "items"), 0o600))
	options.WriteMigrations = dir
	database := filepath.Join(options.WorkDir, store.DatabaseFile)
	before, err := os.ReadFile(database)
	require.NoError(t, err)
	app, _ := setupApp(t, options)

	err = app.Restore(t.Context(), name)

	assert.ErrorContains(t, err, "migrations_refused: migration")
	after, err := os.ReadFile(database)
	require.NoError(t, err)
	assert.Equal(t, before, after)
	written, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, written, 1)
}

func Test_App_Restore_brokenDatabase(t *testing.T) {
	options, name, _ := setupArchived(t)
	database := filepath.Join(options.WorkDir, store.DatabaseFile)
	require.NoError(t, os.WriteFile(database, []byte("not a database"), 0o600))
	app, logs := setupApp(t, options)

	err := app.Restore(t.Context(), name)

	assert.ErrorContains(t, err, store.DatabaseFile)
	assert.ErrorContains(t, err, "move it out of the work directory")
	require.NoError(t, os.Rename(database, filepath.Join(t.TempDir(), store.DatabaseFile)))
	require.NoError(t, app.Restore(t.Context(), name))

	_, stop := startApp(t, app, logs)
	assert.Equal(t, []string{"a"}, titlesOf(t, app))
	require.NoError(t, stop())
}
