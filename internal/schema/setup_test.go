package schema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func setupItemsColumns() map[string][]Column {
	return map[string][]Column{
		"items": {
			{Name: "title", Declared: "TEXT"},
			{Name: "count", Declared: "INTEGER"},
			{Name: "amount", Declared: "REAL"},
			{Name: "parent_id", Declared: "TEXT", References: "parents"},
			{Name: "owner_id", Declared: "TEXT", NotNull: true, References: "parents"},
			{Name: "note", Declared: "TEXT"},
			{Name: "data", Declared: "TEXT"},
			{Name: "blob", Declared: "BLOB"},
		},
		"parents": {{Name: "name", Declared: "TEXT"}},
		"a":       {},
		"a_b":     {},
	}
}

func setupRules(tb testing.TB, blocks ...string) *Rules {
	tb.Helper()
	rules := NewRules()
	for _, block := range blocks {
		decoded, err := DecodeBlock([]byte(block))
		require.NoError(tb, err)
		rules.Apply(decoded)
	}
	return rules
}

func setupSchema(tb testing.TB, columns map[string][]Column, blocks ...string) *Schema {
	tb.Helper()
	s, err := Resolve(setupRules(tb, blocks...), columns)
	require.NoError(tb, err)
	return s
}

func setupField(tb testing.TB, name string, columns []Column, described string) *Field {
	tb.Helper()
	tables := setupItemsColumns()
	tables["items"] = columns
	block := `{}`
	if described != "" {
		block = `{"tables":{"items":{"fields":{"` + name + `":` + described + `}}}}`
	}
	return setupSchema(tb, tables, block).Tables["items"].Field(name)
}
