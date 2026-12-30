package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// said holds the keys of the table's rules the change replaces.
func (w *wantedTable) said() map[string]any {
	var current Definition
	var described []string
	if w.existing != nil {
		current, described = w.existing.Definition(), w.existing.Described
	}
	said := map[string]any{}
	fields := blockFields(w.definition.Fields)
	if w.stale(described) || !sameJSON(blockFields(current.Fields), fields) {
		said["fields"] = w.saidFields(fields)
	}
	if current.API != w.definition.API {
		said["api"] = w.definition.API
	}
	public := w.definition.Public
	retyped := slices.ContainsFunc(w.pairs, (*pair).retyped)
	if !sameJSON(current.Public, public) || (retyped && public != nil) {
		said["public"] = public
	}
	if !maps.Equal(current.Roles, w.definition.Roles) {
		said["roles"] = w.definition.Roles
	}
	if current.Realtime != w.definition.Realtime {
		said["realtime"] = w.definition.Realtime
	}
	return said
}

// stale reports whether the rules in place describe a field the change drops, renames or retypes.
func (w *wantedTable) stale(described []string) bool {
	return slices.ContainsFunc(w.dropped, func(f FieldDefinition) bool { return slices.Contains(described, f.Name) }) ||
		slices.ContainsFunc(w.pairs, func(p *pair) bool {
			return (p.renamed() || p.retyped()) && slices.Contains(described, p.old.Name)
		})
}

// saidFields adds to the fields their former names where a list follows them, nil when there is none.
func (w *wantedTable) saidFields(fields map[string]map[string]any) any {
	for _, p := range w.pairs {
		if p.listing() || p.renamed() && p.wanted.Type.IsList() {
			fields[p.wanted.Name]["was"] = p.old.Name
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

// block says what the change says of the table, nil when nothing.
func (w *wantedTable) block(said map[string]any) (*Block, error) {
	if len(said) == 0 {
		return nil, nil
	}
	return blockOf(map[string]any{"tables": map[string]any{w.name: said}})
}

// blockOf reads a block as a component file would say it.
func blockOf(said map[string]any) (*Block, error) {
	data, err := json.Marshal(said)
	if err != nil {
		return nil, fmt.Errorf("write the block: %w", err)
	}
	return DecodeBlock(data)
}

// blockFields holds what SQL does not say of the fields.
func blockFields(fields []FieldDefinition) map[string]map[string]any {
	said := map[string]map[string]any{}
	for _, field := range fields {
		entry := blockEntry(field)
		inferred := field.Type == "" || field.Type == Text || field.Type == Integer || field.Type == Decimal ||
			(field.Type.IsReference() && entry["on_delete"] == nil)
		bare := field.Pattern == "" && field.Min == nil && field.Max == nil && field.Values == nil &&
			field.Accept == nil
		if !inferred || !bare {
			said[field.Name] = entry
		}
	}
	return said
}

func blockEntry(field FieldDefinition) map[string]any {
	entry := map[string]any{"type": field.Type}
	if field.Pattern != "" {
		entry["pattern"] = field.Pattern
	}
	if field.Min != nil {
		entry["min"] = *field.Min
	}
	if field.Max != nil {
		entry["max"] = *field.Max
	}
	if field.Values != nil {
		entry["values"] = field.Values
	}
	if field.Table != "" {
		entry["table"] = field.Table
	}
	if field.OnDelete != "" && field.OnDelete != Refuse {
		entry["on_delete"] = field.OnDelete
	}
	if field.Accept != nil {
		entry["accept"] = field.Accept
	}
	if field.Shape != "" {
		entry["shape"] = field.Shape
	}
	if field.SRID != nil {
		entry["srid"] = *field.SRID
	}
	return entry
}

// sameJSON compares two values as the JSON they are written in, whatever the order of the keys.
func sameJSON(a, b any) bool {
	first, firstErr := canonicalJSON(a)
	second, secondErr := canonicalJSON(b)
	return firstErr == nil && secondErr == nil && bytes.Equal(first, second)
}

// canonicalJSON writes a value through plain maps, whose keys are sorted.
func canonicalJSON(value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var read any
	if err := json.Unmarshal(data, &read); err != nil {
		return nil, err
	}
	return json.Marshal(read)
}
