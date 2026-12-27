package schema

import (
	"fmt"
	"maps"
	"slices"
)

// listable are the system columns public.fields may name; id always goes out.
var listable = []string{ColumnID, ColumnCreatedAt, ColumnUpdatedAt, ColumnVersion}

func resolvePublic(table *Table, said *publicBlock) (*Public, error) {
	for _, name := range said.fields {
		if err := listed(table, name); err != nil {
			return nil, fmt.Errorf("field %q: %w", name, err)
		}
	}
	public := &Public{Fields: slices.Clone(said.fields), Where: map[string]any{}}
	for _, name := range slices.Sorted(maps.Keys(said.where)) {
		stored, err := condition(table, name, said.where[name])
		if err != nil {
			return nil, fmt.Errorf("where, field %q: %w", name, err)
		}
		public.Where[name] = stored
	}
	return public, nil
}

// Previewed returns the schema with the table of that name, which exists, switched on and served
// under given, or all that is wrong with it. The schema itself is left as it is.
func (s *Schema) Previewed(name string, given *PublicDefinition) (*Schema, []Problem) {
	table := *s.Tables[name]
	c := &checker{}
	table.API, table.Public = true, checkPublic(c, &table, given)
	tables := maps.Clone(s.Tables)
	tables[name] = &table
	return &Schema{Tables: tables, PublicFunctions: s.PublicFunctions}, c.problems
}

// checkPublic holds what a definition would serve of a table against its fields.
func checkPublic(c *checker, table *Table, given *PublicDefinition) *Public {
	public := &Public{Fields: append([]string{}, given.Fields...), Where: map[string]any{}}
	for _, name := range public.Fields {
		if err := listed(table, name); err != nil {
			c.rule("public.fields."+name, err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(given.Where)) {
		stored, err := condition(table, name, given.Where[name])
		if err != nil {
			c.rule("public.where."+name, err)
			continue
		}
		public.Where[name] = stored
	}
	return public
}

func listed(table *Table, name string) error {
	if field := table.Field(name); !slices.Contains(listable, name) && (field == nil || !field.Served()) {
		return refusal("", CodeUnknown, nil, "no such field")
	}
	return nil
}

func condition(table *Table, name string, given any) (any, error) {
	field := table.Field(name)
	switch {
	case field == nil:
		return nil, refusal("", CodeUnknown, nil, "no such field")
	case !field.Can(TakesEquality):
		return nil, refusal("", CodeType, map[string]any{"type": string(field.Type)}, "this field cannot be filtered on")
	}
	stored, ok := literal(field.Type, given)
	if !ok {
		return nil, wrongValue("", given, field.Type)
	}
	return stored, nil
}
