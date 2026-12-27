package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Store_Change_Stale(t *testing.T) {
	_, s := setupItemsStore(t)
	change := setupPut(t, 0, "items", fieldTitle, fieldNumber)

	_, err := s.Change(context.Background(), change)

	var stale *SchemaConflictError
	require.ErrorAs(t, err, &stale)
	assert.Equal(t, 1, stale.Current)
	_, err = s.Plan(context.Background(), change)
	require.ErrorAs(t, err, &stale)
}

func Test_Store_Change_ReadOnly(t *testing.T) {
	cases := []struct {
		name   string
		locked bool
		want   string
	}{
		{name: "no migrations directory", want: "no_directory"},
		{name: "a migrations directory that cannot be written", locked: true, want: "not_writable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupOptions(t.TempDir())
			if c.locked {
				if os.Geteuid() == 0 {
					t.Skip("root writes in any directory")
				}
				opts.MigrationsDir = filepath.Join(t.TempDir(), "migrations")
				require.NoError(t, os.Mkdir(opts.MigrationsDir, 0o500))
				t.Cleanup(func() { _ = os.Chmod(opts.MigrationsDir, 0o755) })
			}
			s := setupStore(t, opts)
			change := setupPut(t, 0, "items", fieldTitle)

			_, err := s.Change(context.Background(), change)

			assert.ErrorIs(t, err, ErrSchemaReadOnly)
			assert.Equal(t, c.want, setupDescribed(t, s).ReadOnly)
			assert.NotEmpty(t, setupPlanned(t, s, change).SQL)
		})
	}
}

func Test_Store_Change_InUse(t *testing.T) {
	opts := setupChangeOptions(t)
	setupWriteFile(t, opts.MigrationsDir, "0001_create_items.sql", setupTable("items", "title TEXT"))
	opts.Hooks = []Hook{{Table: "items"}}
	s := setupStore(t, opts)

	_, err := s.Change(context.Background(), setupDrop(1, "items"))

	var inUse *InUseError
	require.ErrorAs(t, err, &inUse)
	assert.Equal(t, "items", inUse.Table)
}

func Test_Store_Change_Drop(t *testing.T) {
	cases := []struct {
		name        string
		table       string
		wantTable   string
		wantField   string
		wantUnknown bool
	}{
		{name: "a table another one points at is refused", table: "parents", wantTable: "items", wantField: "parent"},
		{name: "a table pointing at itself is dropped", table: "nodes"},
		{name: "an unknown table is refused", table: "nope", wantUnknown: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "parents", fieldTitle)
			setupApply(t, s, "items", fieldTitle, setupRelationField("parent", "parents"))
			setupApply(t, s, "nodes", fieldTitle, setupRelationField("parent", "nodes"))

			planned, err := s.Plan(context.Background(), setupDrop(setupVersion(t, s), c.table))

			switch {
			case c.wantUnknown:
				assert.ErrorIs(t, err, ErrNoTable)
			case c.wantTable != "":
				var referenced *ReferencedError
				require.ErrorAs(t, err, &referenced)
				assert.Equal(t, ReferencedError{Table: c.wantTable, Field: c.wantField}, *referenced)
			default:
				require.NoError(t, err)
				assert.Contains(t, planned.SQL, "DROP TABLE")
			}
		})
	}
}

func Test_Store_Change_ByHand(t *testing.T) {
	cases := []struct {
		name   string
		before string
		after  string
		field  string
	}{
		{name: "a field made a list", before: fieldTitle, after: setupListField("title", "tags"), field: "title"},
		{name: "a list made a field", before: setupListField("labels", "tags"),
			after: `{"name":"labels","type":"text"}`, field: "labels"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "tags", fieldTitle)
			setupApply(t, s, "items", c.before)

			_, err := s.Change(context.Background(), setupPut(t, setupVersion(t, s), "items", c.after))

			var byHand *schema.ByHandError
			require.ErrorAs(t, err, &byHand)
			assert.Equal(t, "items", byHand.Table)
			assert.Equal(t, c.field, byHand.Field)
		})
	}
}

func Test_Store_Change_Component(t *testing.T) {
	cases := []struct {
		name        string
		drop        bool
		definition  string
		wantInvalid bool
	}{
		{name: "a drop is refused", drop: true},
		{name: "a field change is refused", definition: `{"fields":[{"name":"title","type":"text","max":3}]}`},
		{name: "an index change is refused", definition: `{"fields":[{"name":"title","type":"text"}],"indexes":[{"fields":["title"]}]}`},
		{name: "an invalid definition is reported first", definition: `{"fields":[{"name":"Bad","type":"text"}]}`, wantInvalid: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			opts.Series = []Series{setupComponent("lib", setupTable("lib_items", "title TEXT"))}
			s := setupStore(t, opts)
			change := setupDrop(setupVersion(t, s), "lib_items")
			if !c.drop {
				change = setupPutJSON(t, setupVersion(t, s), "lib_items", c.definition)
			}

			_, err := s.Change(context.Background(), change)

			if c.wantInvalid {
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				return
			}
			var component *schema.ComponentTableError
			require.ErrorAs(t, err, &component)
			assert.Equal(t, "lib_items", component.Table)
		})
	}
}

func Test_Store_Change_Directory(t *testing.T) {
	cases := []struct {
		name     string
		prepare  func(tb testing.TB, dir string)
		nothing  bool
		wantFile string
		wantMsg  string
	}{
		{name: "a file never applied", prepare: func(tb testing.TB, dir string) {
			setupWriteFile(tb, dir, "0099_x.sql", "SELECT 1;")
		}, wantFile: "0099_x.sql", wantMsg: "in the directory but never applied"},
		{name: "a file never applied stops a change of nothing too", nothing: true, prepare: func(tb testing.TB, dir string) {
			setupWriteFile(tb, dir, "0099_x.sql", "SELECT 1;")
		}, wantFile: "0099_x.sql", wantMsg: "in the directory but never applied"},
		{name: "a file not named as a migration", prepare: func(tb testing.TB, dir string) {
			setupWriteFile(tb, dir, "bad.sql", "SELECT 1;")
		}, wantFile: "bad.sql", wantMsg: "a migration is named 0001_title.sql"},
		{name: "two files with the same number", prepare: func(tb testing.TB, dir string) {
			setupWriteFile(tb, dir, "0001_other.sql", "SELECT 1;")
		}, wantMsg: "same number as"},
		{name: "an applied file modified", prepare: func(tb testing.TB, dir string) {
			setupWriteFile(tb, dir, "0001_create_items.sql", "SELECT 2;")
		}, wantFile: "0001_create_items.sql", wantMsg: "modified since it was applied"},
		{name: "an applied file missing", prepare: func(tb testing.TB, dir string) {
			require.NoError(tb, os.Remove(filepath.Join(dir, "0001_create_items.sql")))
		}, wantFile: "0001_create_items.sql", wantMsg: "applied but disappeared"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts, s := setupItemsStore(t)
			c.prepare(t, opts.MigrationsDir)
			change := setupPut(t, 1, "items", fieldTitle, fieldNumber)
			if c.nothing {
				change = setupPut(t, 1, "items", fieldTitle)
			}

			_, err := s.Change(context.Background(), change)

			var changed *MigrationsChangedError
			require.ErrorAs(t, err, &changed)
			assert.ErrorContains(t, err, c.wantMsg)
			if c.wantFile != "" {
				assert.Equal(t, c.wantFile, changed.File)
			}
		})
	}
}

func Test_Store_Change_ComponentAPI(t *testing.T) {
	opts := setupChangeOptions(t)
	opts.Series = []Series{setupComponent("lib", setupTable("lib_items", "title TEXT"))}
	s := setupStore(t, opts)
	change := setupMutated(t, s, "lib_items", func(d *schema.Definition) {
		d.API = true
		d.Public = &schema.PublicDefinition{Fields: []string{"title"}}
	})

	planned := setupPlanned(t, s, change)
	setupChanged(t, s, change)

	assert.Contains(t, planned.SQL, `"api"`)
	assert.Contains(t, planned.SQL, `"public"`)
	assert.NotContains(t, planned.SQL, `"type"`)
	assert.True(t, setupDescribed(t, s).Tables["lib_items"].API)
}

func Test_Store_Change_ReadOnlyFirst(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes in any directory")
	}
	opts, s := setupItemsStore(t)
	setupWriteFile(t, opts.MigrationsDir, "0099_x.sql", "SELECT 1;")
	require.NoError(t, os.Chmod(opts.MigrationsDir, 0o500))
	t.Cleanup(func() { _ = os.Chmod(opts.MigrationsDir, 0o755) })

	_, err := s.Change(context.Background(), setupPut(t, 1, "items", fieldTitle, fieldNumber))

	assert.ErrorIs(t, err, ErrSchemaReadOnly)
}
