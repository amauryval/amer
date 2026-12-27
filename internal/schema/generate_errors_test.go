package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_ByHand(t *testing.T) {
	const listsBlock = `{"tables":{"items":{"fields":{"tags":{"type":"relations","table":"parents"}}}}}`
	cases := []struct {
		name      string
		block     string
		code      bool
		edits     []func(*Definition)
		wantField string
	}{
		{name: "a scalar made a list", edits: []func(*Definition){editField("title", func(f *FieldDefinition) {
			f.Type, f.Table = Relations, "parents"
		})}, wantField: "title"},
		{name: "a list made a scalar", block: listsBlock, edits: []func(*Definition){editField("tags",
			func(f *FieldDefinition) { f.Type, f.Table = Text, "" })}, wantField: "tags"},
		{name: "a required change of an unserved column", code: true, edits: []func(*Definition){editField("code",
			func(f *FieldDefinition) { f.Required = true })}, wantField: "code"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			columns := setupItemsColumns()
			if c.code {
				columns["items"] = append(columns["items"], Column{Name: "code", Declared: "VARCHAR(10)"})
			}
			block := c.block
			if block == "" {
				block = `{}`
			}
			in := setupInstance(t, columns, block)
			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})
			var byHand *ByHandError
			require.ErrorAs(t, err, &byHand)
			assert.Equal(t, "items", byHand.Table)
			assert.Equal(t, c.wantField, byHand.Field)
			assert.Nil(t, m)
			assert.Empty(t, problems)
		})
	}
}

func Test_Generate_Opaque(t *testing.T) {
	const listsBlock = `{"tables":{"items":{"fields":{"tags":{"type":"relations","table":"parents"}}}}}`
	cases := []struct {
		name      string
		block     string
		edits     []func(*Definition)
		wantField string
		wantText  string
	}{
		{name: "a field dropped", edits: []func(*Definition){dropField("note")}, wantField: "note"},
		{name: "a list dropped", block: listsBlock, edits: []func(*Definition){dropField("tags")}, wantField: "tags"},
		{name: "a relation made a list", edits: []func(*Definition){editField("parent_id",
			func(f *FieldDefinition) { f.Type = Relations })}, wantField: "parent_id"},
		{name: "a retyped field", edits: []func(*Definition){editField("note",
			func(f *FieldDefinition) { f.Type = Integer })}, wantField: "note"},
		{name: "a field added", edits: []func(*Definition){addField(FieldDefinition{Name: "added", Type: Integer,
			Required: true, Default: 5})}, wantText: `ALTER TABLE "items" ADD COLUMN "added" INTEGER NOT NULL DEFAULT 5;
`},
		{name: "a field renamed", edits: []func(*Definition){editField("note", func(f *FieldDefinition) {
			f.Name, f.Was = "memo", "note"
		})}, wantText: `ALTER TABLE "items" RENAME COLUMN "note" TO "memo";
`},
		{name: "an index added", edits: []func(*Definition){func(d *Definition) {
			d.Indexes = append(d.Indexes, IndexDefinition{Fields: []string{"title", "count"}})
		}}, wantText: `CREATE INDEX "items_title_count_idx" ON "items" ("title", "count");
`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			block := c.block
			if block == "" {
				block = `{}`
			}
			in := setupEdit(setupInstance(t, setupItemsColumns(), block), "items", func(e *Existing) { e.Opaque = true })
			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})
			if c.wantField != "" {
				var byHand *ByHandError
				require.ErrorAs(t, err, &byHand)
				assert.Equal(t, c.wantField, byHand.Field)
				assert.Nil(t, m)
				return
			}
			require.NoError(t, err)
			require.Empty(t, problems)
			require.NotNil(t, m)
			assert.Equal(t, c.wantText, m.Text)
		})
	}
}

func Test_Generate_ComponentTable(t *testing.T) {
	cases := []struct {
		name         string
		opaque       bool
		edits        []func(*Definition)
		wantErr      bool
		wantText     string
		wantProblems []Problem
	}{
		{name: "a field added to a component table is refused", edits: []func(*Definition){
			addField(FieldDefinition{Name: "note", Type: Text})}, wantErr: true},
		{name: "a field dropped from a component table is refused", edits: []func(*Definition){dropField("total")}, wantErr: true},
		{name: "a retype refused even where a by hand change would be", opaque: true,
			edits: []func(*Definition){editField("total", func(f *FieldDefinition) { f.Type = Text })}, wantErr: true},
		{name: "api alone is accepted as a block", edits: []func(*Definition){func(d *Definition) { d.API = true }},
			wantText: "/* amer\n{\n  \"tables\": {\n    \"shop_orders\": {\n      \"api\": true\n    }\n  }\n}\n*/\n"},
		{name: "public alone is accepted as a block", edits: []func(*Definition){func(d *Definition) {
			d.Public = &PublicDefinition{Fields: []string{"total"}, Where: map[string]any{}}
		}}, wantText: "/* amer\n{\n  \"tables\": {\n    \"shop_orders\": {\n      \"public\": {\n        \"fields\": [\n          \"total\"\n        ],\n        \"where\": {}\n      }\n    }\n  }\n}\n*/\n"},
		{name: "an invalid definition gives its problems first", edits: []func(*Definition){
			addField(FieldDefinition{Name: "Bad", Type: Text})},
			wantProblems: []Problem{{Path: "fields.Bad", Code: CodePattern, Params: namePattern}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			columns := setupItemsColumns()
			columns["shop_orders"] = []Column{{Name: "total", Declared: "INTEGER"}, {Name: "placed", Declared: "TEXT"}}
			in := setupInstance(t, columns)
			in.Components = []string{"shop"}
			if c.opaque {
				in = setupEdit(in, "shop_orders", func(e *Existing) { e.Opaque = true })
			}
			m, problems, err := Generate(in, Change{Table: "shop_orders", Put: setupEdited(in, "shop_orders", c.edits...)})
			switch {
			case c.wantErr:
				var componentErr *ComponentTableError
				require.ErrorAs(t, err, &componentErr)
				assert.Equal(t, "shop_orders", componentErr.Table)
				assert.Nil(t, m)
			case c.wantProblems != nil:
				require.NoError(t, err)
				assert.Nil(t, m)
				assert.Equal(t, c.wantProblems, problems)
			default:
				require.NoError(t, err)
				require.NotNil(t, m)
				assert.Empty(t, statementsOf(m.Text))
				assert.Equal(t, c.wantText, m.Text)
			}
		})
	}
}
