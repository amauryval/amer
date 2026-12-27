package schema

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func swapNames(a, b string) func(*Definition) {
	return func(d *Definition) {
		for i := range d.Fields {
			switch d.Fields[i].Name {
			case a:
				d.Fields[i].Name, d.Fields[i].Was = b, a
			case b:
				d.Fields[i].Name, d.Fields[i].Was = a, b
			}
		}
	}
}

func Test_Generate_Rebuild(t *testing.T) {
	const rebuildOf = `CREATE TABLE "rebuild_of_items" (`
	const insertOf = `INSERT INTO "rebuild_of_items" (_rowid, id, created_at, updated_at, _version`
	const dropItems = `DROP TABLE "items"`
	const renameBack = `ALTER TABLE "rebuild_of_items" RENAME TO "items"`
	rebuilt := []string{rebuildOf, insertOf, dropItems, renameBack}
	cases := []struct {
		name         string
		unique       bool
		temporary    bool
		code         string
		edits        []func(*Definition)
		wantPrefixes []string
		wantContains []string
	}{
		{name: "a type changed rebuilds the table", wantPrefixes: rebuilt,
			edits: []func(*Definition){editField("note", func(f *FieldDefinition) { f.Type = Integer })}},
		{name: "a field made required rebuilds the table", wantPrefixes: rebuilt,
			edits: []func(*Definition){editField("note", func(f *FieldDefinition) { f.Required = true })}},
		{name: "a default changed rebuilds the table", wantPrefixes: rebuilt,
			edits: []func(*Definition){editField("count", func(f *FieldDefinition) { f.Default = 7 })}},
		{name: "a relation to another table rebuilds it and keeps its reference", wantPrefixes: rebuilt,
			edits:        []func(*Definition){editField("parent_id", func(f *FieldDefinition) { f.Table = "a" })},
			wantContains: []string{`"parent_id" TEXT REFERENCES "a"(id)`}},
		{name: "two names swapped rebuild the table", wantPrefixes: rebuilt,
			edits: []func(*Definition){swapNames("title", "note")}},
		{name: "a hand-written unique withdrawn rebuilds the table", unique: true, wantPrefixes: rebuilt,
			edits: []func(*Definition){editField("note", func(f *FieldDefinition) { f.Unique = false })}},
		{name: "a kept hand-written unique comes back as a named unique index", unique: true,
			edits:        []func(*Definition){editField("amount", func(f *FieldDefinition) { f.Type = Text })},
			wantPrefixes: rebuilt, wantContains: []string{`CREATE UNIQUE INDEX "items_note_key" ON "items" ("note")`}},
		{name: "a taken temporary name gets a trailing underscore", temporary: true, wantPrefixes: []string{
			`CREATE TABLE "rebuild_of_items_" (`,
			`INSERT INTO "rebuild_of_items_" (_rowid, id, created_at, updated_at, _version`,
			dropItems, `ALTER TABLE "rebuild_of_items_" RENAME TO "items"`},
			edits: []func(*Definition){editField("note", func(f *FieldDefinition) { f.Type = Integer })}},
		{name: "an unserved column keeps its declaration and default", code: `'z'`,
			edits:        []func(*Definition){editField("note", func(f *FieldDefinition) { f.Type = Integer })},
			wantPrefixes: rebuilt, wantContains: []string{`"code" VARCHAR(10) DEFAULT 'z'`}},
		{name: "an unserved column keeps an expression default in parentheses", code: `lower('A')`,
			edits:        []func(*Definition){editField("note", func(f *FieldDefinition) { f.Type = Integer })},
			wantPrefixes: rebuilt, wantContains: []string{`"code" VARCHAR(10) DEFAULT (lower('A'))`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			columns := setupItemsColumns()
			if c.code != "" {
				columns["items"] = append(columns["items"], Column{Name: "code", Declared: "VARCHAR(10)",
					HasDefault: true, Default: c.code})
			}
			if c.unique {
				columnNamed(columns["items"], "note").Unique = true
			}
			if c.temporary {
				columns["rebuild_of_items"] = []Column{}
			}
			in := setupInstance(t, columns, `{}`)
			if c.unique {
				in = setupEdit(in, "items", func(e *Existing) {
					e.Indexes = []Index{{Name: "sqlite_autoindex_items_1", Columns: []string{"note"}, Unique: true}}
				})
			}
			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			statements := statementsOf(m.Text)
			require.GreaterOrEqual(t, len(statements), len(c.wantPrefixes))
			for i, prefix := range c.wantPrefixes {
				assert.True(t, strings.HasPrefix(statements[i], prefix), "statement %d: %q", i, statements[i])
			}
			for _, text := range c.wantContains {
				assert.Contains(t, m.Text, text)
			}
		})
	}
}
