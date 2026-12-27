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
	case !kinds[field.Type].filterable:
		return nil, refusal("", CodeType, map[string]any{"type": string(field.Type)}, "this field cannot be filtered on")
	}
	stored, ok := literal(field.Type, given)
	if !ok {
		return nil, wrongValue("", given, field.Type)
	}
	return stored, nil
}
