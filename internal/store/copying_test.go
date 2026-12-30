package store

import (
	"context"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type copyChange struct {
	name   string
	change func(tb testing.TB, s *Store) SchemaChange
}

func setupCopy(tb testing.TB, s *Store, table string, fields ...string) {
	tb.Helper()
	change := setupPut(tb, setupVersion(tb, s), table, fields...)
	change.Copy = true
	setupChanged(tb, s, change)
}

func setupStoreWithItems(tb testing.TB, opts Options, copied bool) *Store {
	tb.Helper()
	s := setupStore(tb, opts)
	setupApply(tb, s, "parents", fieldTitle)
	items := []string{fieldTitle, setupRelationField("parent", "parents")}
	if copied {
		setupCopy(tb, s, "items", items...)
	} else {
		setupApply(tb, s, "items", items...)
	}
	return s
}

func setupCopied(tb testing.TB, s *Store) string {
	tb.Helper()
	copied, err := readMeta(context.Background(), s.readers, metaCopy)
	require.NoError(tb, err)
	return copied
}

func setupCopyChanges() []copyChange {
	return []copyChange{
		{name: "a drop", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupDrop(setupVersion(tb, s), "items")
		}},
		{name: "a rename", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPutJSON(tb, setupVersion(tb, s), "things", `{"was":"items","fields":[]}`)
		}},
		{name: "a field change", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPut(tb, setupVersion(tb, s), "items", fieldTitle, setupRelationField("parent", "parents"), fieldNumber)
		}},
		{name: "a bound of a field", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPut(tb, setupVersion(tb, s), "items", `{"name":"title","type":"text","max":3}`, setupRelationField("parent", "parents"))
		}},
		{name: "a default of a field", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPut(tb, setupVersion(tb, s), "items", `{"name":"title","type":"text","default":"x"}`, setupRelationField("parent", "parents"))
		}},
		{name: "a rule of the table", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupMutated(tb, s, "items", func(d *schema.Definition) {
				d.Public = &schema.PublicDefinition{Fields: []string{"title"}}
			})
		}},
		{name: "an API turned on", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupMutated(tb, s, "items", func(d *schema.Definition) {
				d.API = true
				d.Public = &schema.PublicDefinition{Fields: []string{"title"}}
			})
		}},
		{name: "a version serving it", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupAPIChange(setupVersion(tb, s), schema.VersionChange{API: "shop", Create: true,
				Put: &schema.VersionContent{Tables: setupBaseTables()}})
		}},
		{name: "a field of another table referencing it", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPut(tb, setupVersion(tb, s), "links", fieldTitle, setupRelationField("item", "items"))
		}},
	}
}

func Test_Store_Copy_Refused(t *testing.T) {
	for _, c := range setupCopyChanges() {
		t.Run(c.name, func(t *testing.T) {
			s := setupStoreWithItems(t, setupChangeOptions(t), true)

			_, err := s.Change(context.Background(), c.change(t, s))

			var inUse *InUseError
			require.ErrorAs(t, err, &inUse)
			assert.Equal(t, "items", inUse.Table)
		})
	}
}

func Test_Store_Copy_Allowed(t *testing.T) {
	cases := []struct {
		name string
		run  func(tb testing.TB, s *Store) error
	}{
		{name: "another table may change", run: func(tb testing.TB, s *Store) error {
			_, err := s.Change(context.Background(), setupPut(tb, setupVersion(tb, s), "parents", fieldTitle, fieldNumber))
			return err
		}},
		{name: "the same definition is put again", run: func(tb testing.TB, s *Store) error {
			_, err := s.Change(context.Background(), setupPut(tb, setupVersion(tb, s), "items", fieldTitle, setupRelationField("parent", "parents")))
			return err
		}},
		{name: "a function may change", run: func(tb testing.TB, s *Store) error {
			_, err := s.Change(context.Background(), SchemaChange{Change: schema.Change{Function: "f",
				Access: schema.FunctionAccess{Public: true}}, Version: setupVersion(tb, s)})
			return err
		}},
		{name: "its records may be written", run: func(tb testing.TB, s *Store) error {
			return s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Create("items", Record{"title": "a"})
				return err
			})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStoreWithItems(t, setupChangeOptions(t), true)

			require.NoError(t, c.run(t, s))
		})
	}
}

func Test_Store_EndCopy(t *testing.T) {
	for _, c := range setupCopyChanges() {
		t.Run(c.name, func(t *testing.T) {
			s := setupStoreWithItems(t, setupChangeOptions(t), true)
			assert.Equal(t, "items", setupCopied(t, s))

			require.NoError(t, s.EndCopy(context.Background()))

			assert.Empty(t, setupCopied(t, s))
			_, err := s.Change(context.Background(), c.change(t, s))
			require.NoError(t, err)
		})
	}
}

func Test_Store_RemoveUnfinishedCopy(t *testing.T) {
	cases := []struct {
		name     string
		copied   bool
		ended    bool
		wantKept bool
	}{
		{name: "a copy not ended is dropped", copied: true},
		{name: "a copy ended is kept", copied: true, ended: true, wantKept: true},
		{name: "without a copy, nothing is dropped", wantKept: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStoreWithItems(t, setupChangeOptions(t), c.copied)
			if c.ended {
				require.NoError(t, s.EndCopy(context.Background()))
			}

			require.NoError(t, s.RemoveUnfinishedCopy(context.Background()))

			tables := setupDescribed(t, s).Tables
			_, kept := tables["items"]
			assert.Equal(t, c.wantKept, kept)
			assert.Contains(t, tables, "parents")
			assert.Empty(t, setupCopied(t, s))
		})
	}
}

func Test_Open_UnfinishedCopy(t *testing.T) {
	cases := []struct {
		name       string
		checking   bool
		wantKept   bool
		wantCopied string
	}{
		{name: "a copy cut short is dropped on open"},
		{name: "a copy cut short is left when checking", checking: true, wantKept: true, wantCopied: "items"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			s := setupStoreWithItems(t, opts, true)
			setupCreate(t, s, "items", Record{"title": "a"})
			require.NoError(t, s.Close())

			opts.Checking = c.checking
			reopened := setupStore(t, opts)

			tables := setupDescribed(t, reopened).Tables
			_, kept := tables["items"]
			assert.Equal(t, c.wantKept, kept)
			assert.Contains(t, tables, "parents")
			assert.Equal(t, c.wantCopied, setupCopied(t, reopened))
			if c.wantKept {
				assert.Equal(t, 1, setupCount(t, reopened, "SELECT count(*) FROM items"))
				return
			}
			setupApply(t, reopened, "items", fieldTitle)
			assert.Equal(t, 0, setupCount(t, reopened, "SELECT count(*) FROM items"))
		})
	}
}
