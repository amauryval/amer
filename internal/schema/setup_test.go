package schema

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func setupItemsColumns() map[string][]Column {
	return map[string][]Column{
		"items": {
			{Name: "title", Declared: "TEXT"},
			{Name: "count", Declared: "INTEGER", HasDefault: true, Default: "5"},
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

func setupInstance(tb testing.TB, columns map[string][]Column, blocks ...string) Instance {
	tb.Helper()
	rules := setupRules(tb, blocks...)
	s, err := Resolve(rules, columns)
	require.NoError(tb, err)
	in := Instance{Tables: map[string]Existing{}}
	for name, table := range s.Tables {
		in.Tables[name] = Existing{Table: table, Columns: columns[name], Described: rules.Described(name)}
	}
	return in
}

func setupEdit(in Instance, table string, edit func(*Existing)) Instance {
	existing := in.Tables[table]
	edit(&existing)
	in.Tables[table] = existing
	return in
}

func setupDefinition(tb testing.TB, data string) *Definition {
	tb.Helper()
	definition, err := DecodeDefinition([]byte(data))
	require.NoError(tb, err)
	return definition
}

func setupEdited(in Instance, table string, edits ...func(*Definition)) *Definition {
	definition := in.Tables[table].Definition()
	for _, edit := range edits {
		edit(&definition)
	}
	return &definition
}

func addField(field FieldDefinition) func(*Definition) {
	return func(d *Definition) {
		d.Fields = append(d.Fields, field)
	}
}

func dropField(name string) func(*Definition) {
	return func(d *Definition) {
		d.Fields = slices.DeleteFunc(d.Fields, func(f FieldDefinition) bool { return f.Name == name })
	}
}

func editField(name string, edit func(*FieldDefinition)) func(*Definition) {
	return func(d *Definition) {
		for i := range d.Fields {
			if d.Fields[i].Name == name {
				edit(&d.Fields[i])
			}
		}
	}
}

func columnNamed(columns []Column, name string) *Column {
	for i := range columns {
		if columns[i].Name == name {
			return &columns[i]
		}
	}
	return nil
}

// textOf writes the statements of an effect, then its rules as they are kept.
func textOf(tb testing.TB, effect *Effect) string {
	tb.Helper()
	var text strings.Builder
	for _, statement := range effect.Statements {
		text.WriteString(statement + ";\n")
	}
	if effect.Block != nil {
		rules := NewRules()
		rules.Apply(effect.Block)
		encoded, err := rules.Encode()
		require.NoError(tb, err)
		text.WriteString(encoded)
	}
	return text.String()
}

func keysOf(m map[string]string) []string {
	return slices.Sorted(maps.Keys(m))
}
