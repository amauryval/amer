package store

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	rebuildParent = `{"name":"parent","type":"relation","table":"parents","on_delete":"cascade"}`
	rebuildLabels = `{"name":"labels","type":"relations","table":"tags"}`
	rebuildNote   = `{"name":"item","type":"relation","table":"items","on_delete":"cascade"}`
)

func setupRebuild(tb testing.TB) (*Store, Record, string) {
	tb.Helper()
	s := setupStore(tb, setupChangeOptions(tb))
	setupApply(tb, s, "parents", fieldTitle)
	setupApply(tb, s, "tags", fieldTitle)
	setupApply(tb, s, "items", fieldTitle, fieldNumber, rebuildParent, rebuildLabels)
	setupApply(tb, s, "notes", rebuildNote)
	parent := setupCreatedID(tb, s, "parents", Record{"title": "p"})
	tag := setupCreatedID(tb, s, "tags", Record{"title": "t"})
	item := setupCreate(tb, s, "items", Record{"title": "x", "n": 3, "parent": parent, "labels": []string{tag}})
	note := setupCreatedID(tb, s, "notes", Record{"item": item[columnID]})
	return s, item, note
}

func setupDeleteRecord(tb testing.TB, s *Store, table, id string) {
	tb.Helper()
	record := setupGet(tb, s, table, id)
	setupWrite(tb, s, func(tx *Tx) error {
		return tx.Delete(table, id, record[columnVersion].(int64))
	})
}

func Test_Store_Change_Rebuild(t *testing.T) {
	cases := []struct {
		name  string
		field string
	}{
		{name: "a type change", field: `{"name":"n","type":"decimal"}`},
		{name: "a required change", field: `{"name":"n","type":"integer","required":true}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, item, note := setupRebuild(t)
			id := item[columnID].(string)
			rowid := setupRowID(t, s, "items", id)
			before := setupGet(t, s, "items", id)

			setupApply(t, s, "items", fieldTitle, c.field, rebuildParent, rebuildLabels)

			after := setupGet(t, s, "items", id)
			assert.Equal(t, rowid, setupRowID(t, s, "items", id))
			for _, name := range []string{columnID, columnVersion, columnCreatedAt, columnUpdatedAt, "parent", "labels"} {
				assert.Equal(t, before[name], after[name], name)
			}
			assert.Equal(t, id, setupGet(t, s, "notes", note)["item"])
			setupDeleteRecord(t, s, "items", id)
			assert.Equal(t, 0, setupCount(t, s, "SELECT count(*) FROM notes"))
		})
	}
}

func Test_Store_Change_RebuildDefault(t *testing.T) {
	s, item, _ := setupRebuild(t)
	empty := setupCreatedID(t, s, "items", Record{"title": "e"})

	setupApply(t, s, "items", fieldTitle, `{"name":"n","type":"integer","default":7}`, rebuildParent, rebuildLabels)

	assert.Equal(t, int64(3), setupGet(t, s, "items", item[columnID].(string))["n"])
	assert.Nil(t, setupGet(t, s, "items", empty)["n"])
}

func setupOpaqueStore(tb testing.TB, scripts ...string) *Store {
	tb.Helper()
	opts := setupChangeOptions(tb)
	for i, script := range scripts {
		setupWriteFile(tb, opts.MigrationsDir, fmt.Sprintf("%04d_step.sql", i+1), script)
	}
	return setupStore(tb, opts)
}

func setupMutated(tb testing.TB, s *Store, table string, mutate func(*schema.Definition)) SchemaChange {
	tb.Helper()
	described := setupDescribed(tb, s)
	definition := described.Tables[table].Definition
	definition.Fields = slices.Clone(definition.Fields)
	definition.Indexes = slices.Clone(definition.Indexes)
	mutate(&definition)
	return SchemaChange{Change: schema.Change{Table: table, Put: &definition}, Version: described.Version}
}

func Test_Store_Change_Opaque(t *testing.T) {
	kinds := []struct {
		name       string
		constraint bool
		scripts    []string
	}{
		{name: "a check", scripts: []string{setupTable("items", "title TEXT", "n INTEGER CHECK (n > 0)")}},
		{name: "a collation", scripts: []string{setupTable("items", "title TEXT COLLATE NOCASE", "n INTEGER")}},
		{name: "a table-level unique", constraint: true, scripts: []string{
			setupTable("items", "title TEXT", "n INTEGER", "UNIQUE (title, n)"),
		}},
		{name: "a foreign key to another column", constraint: true, scripts: []string{
			setupTable("parents", "title TEXT UNIQUE"),
			setupTable("items", "title TEXT", "n INTEGER", "ref TEXT REFERENCES parents(title)"),
		}},
		{name: "a trigger", scripts: []string{
			setupTable("items", "title TEXT", "n INTEGER"),
			`CREATE TRIGGER items_seen AFTER INSERT ON items BEGIN SELECT 1; END;`,
		}},
		{name: "a view", scripts: []string{
			setupTable("items", "title TEXT", "n INTEGER"),
			`CREATE VIEW items_view AS SELECT title FROM items;`,
		}},
		{name: "a partial index", scripts: []string{
			setupTable("items", "title TEXT", "n INTEGER"),
			`CREATE UNIQUE INDEX items_title ON items (title) WHERE n > 0;`,
		}},
		{name: "a descending index", scripts: []string{
			setupTable("items", "title TEXT", "n INTEGER"),
			`CREATE INDEX items_n ON items (n DESC);`,
		}},
	}
	for _, k := range kinds {
		t.Run(k.name+", a dropped field is refused", func(t *testing.T) {
			s := setupOpaqueStore(t, k.scripts...)
			change := setupMutated(t, s, "items", func(d *schema.Definition) {
				d.Fields = slices.DeleteFunc(d.Fields, func(f schema.FieldDefinition) bool { return f.Name == "n" })
				d.Indexes = slices.DeleteFunc(d.Indexes, func(i schema.IndexDefinition) bool { return slices.Contains(i.Fields, "n") })
			})

			_, err := s.Change(context.Background(), change)

			var byHand *schema.ByHandError
			require.ErrorAs(t, err, &byHand)
			assert.Equal(t, "items", byHand.Table)
			if !k.constraint {
				assert.Equal(t, "n", byHand.Field)
			}
		})
		t.Run(k.name+", an added field is accepted", func(t *testing.T) {
			s := setupOpaqueStore(t, k.scripts...)
			change := setupMutated(t, s, "items", func(d *schema.Definition) {
				d.Fields = append(d.Fields, schema.FieldDefinition{Name: "extra", Type: schema.Text})
			})

			_, err := s.Change(context.Background(), change)

			require.NoError(t, err)
		})
		t.Run(k.name+", a renamed field is accepted", func(t *testing.T) {
			s := setupOpaqueStore(t, k.scripts...)
			change := setupMutated(t, s, "items", func(d *schema.Definition) {
				for i := range d.Fields {
					if d.Fields[i].Name == "title" {
						d.Fields[i].Name, d.Fields[i].Was = "heading", "title"
					}
				}
				for _, index := range d.Indexes {
					for j, name := range index.Fields {
						if name == "title" {
							index.Fields[j] = "heading"
						}
					}
				}
			})

			_, err := s.Change(context.Background(), change)

			require.NoError(t, err)
		})
		t.Run(k.name+", an added index is accepted", func(t *testing.T) {
			s := setupOpaqueStore(t, k.scripts...)
			change := setupMutated(t, s, "items", func(d *schema.Definition) {
				d.Indexes = append(d.Indexes, schema.IndexDefinition{Fields: []string{"title"}})
			})

			_, err := s.Change(context.Background(), change)

			require.NoError(t, err)
		})
	}
}

func setupRetype(d *schema.Definition, name string, typ schema.Type) {
	for i := range d.Fields {
		if d.Fields[i].Name == name {
			d.Fields[i].Type = typ
		}
	}
}

func Test_Store_Change_Swap(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "items", fieldTitle, `{"name":"p","type":"integer"}`, `{"name":"q","type":"integer"}`)
	id := setupCreatedID(t, s, "items", Record{"p": 1, "q": 2})
	rowid := setupRowID(t, s, "items", id)
	change := setupPut(t, setupVersion(t, s), "items", fieldTitle,
		`{"name":"p","was":"q","type":"integer"}`, `{"name":"q","was":"p","type":"integer"}`)

	planned := setupPlanned(t, s, change)
	setupChanged(t, s, change)

	assert.Contains(t, planned.SQL, "rebuild_of_items")
	got := setupGet(t, s, "items", id)
	assert.Equal(t, int64(2), got["p"])
	assert.Equal(t, int64(1), got["q"])
	assert.Equal(t, rowid, setupRowID(t, s, "items", id))
}

func Test_Store_Change_UniqueWithdrawn(t *testing.T) {
	opts := setupChangeOptions(t)
	setupWriteFile(t, opts.MigrationsDir, "0001_create_items.sql", setupTable("items", "code TEXT UNIQUE", "n INTEGER"))
	s := setupStore(t, opts)
	setupCreatedID(t, s, "items", Record{"code": "x"})
	withdraw := setupMutated(t, s, "items", func(d *schema.Definition) {
		for i := range d.Fields {
			if d.Fields[i].Name == "code" {
				d.Fields[i].Unique = false
			}
		}
		d.Indexes = slices.DeleteFunc(d.Indexes, func(i schema.IndexDefinition) bool { return slices.Contains(i.Fields, "code") })
	})
	setupChanged(t, s, withdraw)
	setupCreatedID(t, s, "items", Record{"code": "x"})

	setupChanged(t, s, setupMutated(t, s, "items", func(d *schema.Definition) { setupRetype(d, "n", schema.Decimal) }))

	setupCreatedID(t, s, "items", Record{"code": "x"})
	assert.Equal(t, 3, setupCount(t, s, "SELECT count(*) FROM items WHERE code = 'x'"))
}

func Test_Store_Change_ExpressionDefault(t *testing.T) {
	opts := setupChangeOptions(t)
	setupWriteFile(t, opts.MigrationsDir, "0001_create_items.sql", setupTable("items", "x TEXT DEFAULT ('a' || 'b')", "n INTEGER"))
	s := setupStore(t, opts)
	before := setupCreatedID(t, s, "items", Record{"n": 1})

	setupChanged(t, s, setupMutated(t, s, "items", func(d *schema.Definition) { setupRetype(d, "n", schema.Decimal) }))

	after := setupCreatedID(t, s, "items", Record{"n": 2})
	assert.Equal(t, "ab", setupGet(t, s, "items", before)["x"])
	assert.Equal(t, "ab", setupGet(t, s, "items", after)["x"])
}
