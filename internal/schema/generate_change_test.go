package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_InPlace(t *testing.T) {
	cases := []struct {
		name      string
		block     string
		indexes   []Index
		taken     []string
		edits     []func(*Definition)
		wantText  string
		wantLost  []string
		wantTitle string
	}{
		{name: "a field added is an ADD COLUMN with its default", wantTitle: "change_items",
			edits: []func(*Definition){addField(FieldDefinition{Name: "added", Type: Integer, Required: true, Default: 5})},
			wantText: `ALTER TABLE "items" ADD COLUMN "added" INTEGER NOT NULL DEFAULT 5;
`},
		{name: "a field renamed with was is a RENAME COLUMN", wantTitle: "change_items",
			edits: []func(*Definition){editField("note", func(f *FieldDefinition) { f.Name, f.Was = "memo", "note" })},
			wantText: `ALTER TABLE "items" RENAME COLUMN "note" TO "memo";
`},
		{name: "a field dropped is a DROP COLUMN, its records lost", wantTitle: "change_items",
			edits: []func(*Definition){dropField("note")},
			wantText: `ALTER TABLE "items" DROP COLUMN "note";
`, wantLost: []string{"note"}},
		{name: "a relation dropped is a DROP COLUMN", wantTitle: "change_items",
			edits: []func(*Definition){dropField("parent_id")},
			wantText: `ALTER TABLE "items" DROP COLUMN "parent_id";
`, wantLost: []string{"parent_id"}},
		{name: "an index over a dropped field is dropped before the column",
			indexes: []Index{{Name: "items_note_idx", Columns: []string{"note"}, Declared: true}}, wantTitle: "change_items",
			edits: []func(*Definition){dropField("note"), func(d *Definition) { d.Indexes = nil }},
			wantText: `DROP INDEX "items_note_idx";
ALTER TABLE "items" DROP COLUMN "note";
`, wantLost: []string{"note"}},
		{name: "a declared index is a CREATE INDEX named after its columns", wantTitle: "change_items",
			edits: []func(*Definition){func(d *Definition) {
				d.Indexes = append(d.Indexes, IndexDefinition{Fields: []string{"title", "count"}})
			}},
			wantText: `CREATE INDEX "items_title_count_idx" ON "items" ("title", "count");
`},
		{name: "a taken index name gets _2", wantTitle: "change_items", taken: []string{"items_title_count_idx"},
			edits: []func(*Definition){func(d *Definition) {
				d.Indexes = append(d.Indexes, IndexDefinition{Fields: []string{"title", "count"}})
			}},
			wantText: `CREATE INDEX "items_title_count_idx_2" ON "items" ("title", "count");
`},
		{name: "a change of api alone is a block with no statement", wantTitle: "change_items",
			edits: []func(*Definition){func(d *Definition) { d.API = true }},
			wantText: `/* amer
{
  "tables": {
    "items": {
      "api": true
    }
  }
}
*/
`},
		{name: "public withdrawn is written as null", block: `{"tables":{"items":{"public":{"fields":["title"]}}}}`,
			wantTitle: "change_items", edits: []func(*Definition){func(d *Definition) { d.Public = nil }},
			wantText: `/* amer
{
  "tables": {
    "items": {
      "public": null
    }
  }
}
*/
`},
		{name: "an identical definition writes nothing", wantTitle: "change_items", wantText: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			block := c.block
			if block == "" {
				block = `{}`
			}
			in := setupInstance(t, setupItemsColumns(), block)
			in = setupEdit(in, "items", func(e *Existing) { e.Indexes = c.indexes })
			in = setupEdit(in, "parents", func(e *Existing) {
				for _, name := range c.taken {
					e.Indexes = append(e.Indexes, Index{Name: name})
				}
			})
			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			assert.Equal(t, c.wantTitle, m.Title)
			assert.Equal(t, c.wantText, m.Text)
			assert.ElementsMatch(t, c.wantLost, keysOf(m.Lost))
		})
	}
}
