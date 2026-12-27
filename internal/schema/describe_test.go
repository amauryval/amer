package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Existing_Definition_Indexes(t *testing.T) {
	cases := []struct {
		name        string
		indexes     []Index
		wantIndexes []IndexDefinition
	}{
		{name: "a plain index is listed", indexes: []Index{{Name: "items_title_count_idx", Columns: []string{"title", "count"}}},
			wantIndexes: []IndexDefinition{{Fields: []string{"title", "count"}}}},
		{name: "a unique over several columns is listed as unique", indexes: []Index{{Name: "items_title_count_key",
			Columns: []string{"title", "count"}, Unique: true}},
			wantIndexes: []IndexDefinition{{Fields: []string{"title", "count"}, Unique: true}}},
		{name: "a unique over one field is left to the field", indexes: []Index{{Name: "items_title_key",
			Columns: []string{"title"}, Unique: true}}, wantIndexes: []IndexDefinition{}},
		{name: "a declared unique over a system column is listed", indexes: []Index{{Name: "items_created_key",
			Columns: []string{"created_at"}, Unique: true, Declared: true}},
			wantIndexes: []IndexDefinition{{Fields: []string{"created_at"}, Unique: true}}},
		{name: "the automatic unique of id is not listed", indexes: []Index{{Name: "sqlite_autoindex_items_1",
			Columns: []string{"id"}, Unique: true}}, wantIndexes: []IndexDefinition{}},
		{name: "an index with a descending or special order is not listed", indexes: []Index{{Name: "items_title_idx",
			Columns: []string{"title"}, Special: true}}, wantIndexes: []IndexDefinition{}},
		{name: "a partial index is not listed", indexes: []Index{{Name: "items_title_idx",
			Columns: []string{"title"}, Partial: true}}, wantIndexes: []IndexDefinition{}},
		{name: "an expression index is not listed", indexes: []Index{{Name: "items_expr_idx",
			Columns: []string{""}}}, wantIndexes: []IndexDefinition{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())
			in = setupEdit(in, "items", func(e *Existing) { e.Indexes = c.indexes })
			assert.Equal(t, c.wantIndexes, in.Tables["items"].Definition().Indexes)
		})
	}
}

func Test_Existing_Definition_Defaults(t *testing.T) {
	cases := []struct {
		name     string
		declared string
		sql      string
		want     any
	}{
		{name: "a text literal", declared: "TEXT", sql: "'x'", want: "x"},
		{name: "a quoted quote is unescaped", declared: "TEXT", sql: "'it''s'", want: "it's"},
		{name: "an integer literal", declared: "INTEGER", sql: "5", want: int64(5)},
		{name: "a negative decimal literal", declared: "REAL", sql: "-1.5", want: float64(-1.5)},
		{name: "an integer expression is given as its SQL", declared: "INTEGER", sql: "5-3", want: "5-3"},
		{name: "a text expression is given as its SQL", declared: "TEXT", sql: "'a' || 'b'", want: "'a' || 'b'"},
		{name: "no default is nil", declared: "TEXT", want: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			columns := map[string][]Column{"items": {{Name: "value", Declared: c.declared,
				HasDefault: c.sql != "", Default: c.sql}}}
			in := setupInstance(t, columns)
			definition := in.Tables["items"].Definition()
			require.Len(t, definition.Fields, 1)
			assert.Equal(t, c.want, definition.Fields[0].Default)
		})
	}
}

func Test_Existing_Definition_Public(t *testing.T) {
	cases := []struct {
		name       string
		block      string
		wantAPI    bool
		wantPublic *PublicDefinition
	}{
		{name: "a table without public has none", block: `{}`},
		{name: "api is described", block: `{"tables":{"items":{"api":true}}}`, wantAPI: true},
		{name: "public fields and a where in stored form are described",
			block:      `{"tables":{"items":{"public":{"fields":["title"],"where":{"count":3}}}}}`,
			wantPublic: &PublicDefinition{Fields: []string{"title"}, Where: map[string]any{"count": int64(3)}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns(), c.block)
			definition := in.Tables["items"].Definition()
			assert.Equal(t, c.wantAPI, definition.API)
			assert.Equal(t, c.wantPublic, definition.Public)
		})
	}
}
