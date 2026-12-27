package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupItemsStore(tb testing.TB) (Options, *Store) {
	tb.Helper()
	opts := setupChangeOptions(tb)
	s := setupStore(tb, opts)
	setupApply(tb, s, "items", fieldTitle)
	return opts, s
}

func Test_Store_Change_File(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	require.NoDirExists(t, opts.MigrationsDir)
	change := setupPut(t, 0, "items", fieldTitle)
	planned := setupPlanned(t, s, change)
	require.NoDirExists(t, opts.MigrationsDir)

	setupChanged(t, s, change)

	assert.Equal(t, []string{"0001_create_items.sql"}, setupFiles(t, opts.MigrationsDir))
	content, err := os.ReadFile(filepath.Join(opts.MigrationsDir, "0001_create_items.sql"))
	require.NoError(t, err)
	assert.Equal(t, planned.SQL, string(content))
	assert.Contains(t, planned.SQL, "CREATE TABLE \"items\" (\n  _rowid INTEGER PRIMARY KEY,")
}

func Test_Store_Change_Name(t *testing.T) {
	cases := []struct {
		name     string
		drop     bool
		fields   []string
		wantName string
	}{
		{name: "a change takes the next number", fields: []string{fieldTitle, fieldNumber}, wantName: "0002_change_items.sql"},
		{name: "a drop takes the next number", drop: true, wantName: "0002_drop_items.sql"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts, s := setupItemsStore(t)

			change := setupPut(t, 1, "items", c.fields...)
			if c.drop {
				change = setupDrop(1, "items")
			}
			setupChanged(t, s, change)

			assert.Contains(t, setupFiles(t, opts.MigrationsDir), c.wantName)
		})
	}
}

func Test_Store_Change_Identical(t *testing.T) {
	opts, s := setupItemsStore(t)
	before := setupFiles(t, opts.MigrationsDir)

	planned := setupPlanned(t, s, setupPut(t, 1, "items", fieldTitle))
	version := setupChanged(t, s, setupPut(t, 1, "items", fieldTitle))

	assert.Empty(t, planned.SQL)
	assert.Equal(t, 1, version)
	assert.Equal(t, before, setupFiles(t, opts.MigrationsDir))
}

func Test_Store_Change_Served(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "items", fieldTitle)
	id := setupCreatedID(t, s, "items", Record{"title": "x"})
	assert.Equal(t, "x", setupGet(t, s, "items", id)["title"])

	setupApply(t, s, "items", fieldTitle, fieldNumber)
	id = setupCreatedID(t, s, "items", Record{"title": "y", "n": 4})

	assert.Equal(t, int64(4), setupGet(t, s, "items", id)["n"])
}

func Test_Store_Change_Failed(t *testing.T) {
	opts, s := setupItemsStore(t)
	obstacle := filepath.Join(opts.MigrationsDir, "0002_change_items.sql")
	require.NoError(t, os.Mkdir(obstacle, 0o755))
	version := setupVersion(t, s)

	_, err := s.Change(context.Background(), setupPut(t, version, "items", fieldTitle, fieldNumber))

	require.Error(t, err)
	assert.Equal(t, version, setupVersion(t, s))
	leftovers, err := filepath.Glob(filepath.Join(opts.MigrationsDir, ".amer-*"))
	require.NoError(t, err)
	assert.Empty(t, leftovers)
	assert.Equal(t, []string{"0001_create_items.sql", "0002_change_items.sql"}, setupFiles(t, opts.MigrationsDir))
	assert.Nil(t, setupSchema(s).Tables["items"].Field("n"))
	id := setupCreatedID(t, s, "items", Record{"title": "x"})
	assert.Equal(t, "x", setupGet(t, s, "items", id)["title"])
}

func Test_Store_Plan(t *testing.T) {
	cases := []struct {
		name     string
		drop     bool
		wantLost map[string]int
	}{
		{name: "a new table loses nothing", wantLost: map[string]int{}},
		{name: "a dropped table counts its records", drop: true, wantLost: map[string]int{"items": 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts, s := setupItemsStore(t)
			setupCreatedID(t, s, "items", Record{"title": "a"})
			setupCreatedID(t, s, "items", Record{"title": "b"})
			change := setupPut(t, 1, "parents", fieldTitle)
			if c.drop {
				change = setupDrop(1, "items")
			}

			planned := setupPlanned(t, s, change)

			assert.NotEmpty(t, planned.SQL)
			assert.Equal(t, c.wantLost, planned.Lost)
			assert.Equal(t, []string{"0001_create_items.sql"}, setupFiles(t, opts.MigrationsDir))
		})
	}
}

func Test_Store_MigrationFile(t *testing.T) {
	opts, s := setupItemsStore(t)
	content, err := os.ReadFile(filepath.Join(opts.MigrationsDir, "0001_create_items.sql"))
	require.NoError(t, err)

	name, body, err := s.MigrationFile(1)

	require.NoError(t, err)
	assert.Equal(t, "0001_create_items.sql", name)
	assert.Equal(t, content, body)
	_, _, err = s.MigrationFile(2)
	assert.ErrorIs(t, err, ErrNotFound)
}

func Test_Store_Change_Uncommitted(t *testing.T) {
	cases := []struct {
		name      string
		prior     bool
		file      string
		wantTable string
		wantVers  int
	}{
		{name: "a file of a new directory is applied at the start", file: "0001_create_items.sql", wantTable: "items", wantVers: 1},
		{name: "a file added after the last start is applied at the next one", prior: true, file: "0002_create_other.sql",
			wantTable: "other", wantVers: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			if c.prior {
				first := setupStore(t, opts)
				setupApply(t, first, "items", fieldTitle)
				require.NoError(t, first.Close())
			}
			setupWriteFile(t, opts.MigrationsDir, c.file, setupTable(c.wantTable, "title TEXT"))

			s := setupStore(t, opts)

			assert.Equal(t, c.wantVers, setupVersion(t, s))
			assert.NotNil(t, setupSchema(s).Tables[c.wantTable])
		})
	}
}

func Test_Store_Open_MigrationsFiles(t *testing.T) {
	opts := setupChangeOptions(t)
	opts.Series = []Series{setupItemsSeries()}

	_, err := Open(context.Background(), opts)

	assert.ErrorContains(t, err, "both")
}
