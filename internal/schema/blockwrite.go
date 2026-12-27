package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// said holds the keys of the table's rules the change replaces.
func (w *wantedTable) said() map[string]any {
	var current Definition
	var described []string
	if w.existing != nil {
		current, described = w.existing.Definition(), w.existing.Described
	}
	said := map[string]any{}
	retyped := slices.ContainsFunc(w.pairs, (*pair).retyped)
	stale := slices.ContainsFunc(w.dropped, func(f FieldDefinition) bool { return slices.Contains(described, f.Name) }) ||
		slices.ContainsFunc(w.pairs, func(p *pair) bool {
			return (p.renamed() || p.retyped()) && slices.Contains(described, p.old.Name)
		})
	fields := blockFields(w.definition.Fields)
	if stale || !sameJSON(blockFields(current.Fields), fields) {
		for _, p := range w.pairs {
			if p.listing() || p.renamed() && p.wanted.Type == Relations {
				fields[p.wanted.Name]["was"] = p.old.Name
			}
		}
		said["fields"] = fields
		if len(fields) == 0 {
			said["fields"] = nil
		}
	}
	if current.API != w.definition.API {
		said["api"] = w.definition.API
	}
	public := w.definition.Public
	if !sameJSON(current.Public, public) || (retyped && public != nil) {
		said["public"] = public
	}
	return said
}

// block writes what the change says of the table, "" when nothing.
func (w *wantedTable) block(said map[string]any) (string, error) {
	if len(said) == 0 {
		return "", nil
	}
	return blockText(map[string]any{"tables": map[string]any{w.name: said}})
}

// blockFields holds what SQL does not say of the fields.
func blockFields(fields []FieldDefinition) map[string]map[string]any {
	said := map[string]map[string]any{}
	for _, field := range fields {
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
		inferred := field.Type == "" || field.Type == Text || field.Type == Integer || field.Type == Decimal ||
			(field.Type == Relation && entry["on_delete"] == nil)
		bare := field.Pattern == "" && field.Min == nil && field.Max == nil && field.Values == nil
		if !inferred || !bare {
			said[field.Name] = entry
		}
	}
	return said
}

// blockText writes the block of a migration; a text holding the end of a comment is escaped.
func blockText(block map[string]any) (string, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(block); err != nil {
		return "", fmt.Errorf("write the block: %w", err)
	}
	return "/* amer\n" + strings.ReplaceAll(out.String(), "*/", `*\/`) + "*/\n", nil
}

// sameJSON compares two values as the JSON they are written in.
func sameJSON(a, b any) bool {
	return reflect.DeepEqual(plain(a), plain(b))
}

func plain(value any) any {
	data, err := json.Marshal(value)
	if err != nil {
		return value
	}
	var read any
	if json.Unmarshal(data, &read) != nil {
		return value
	}
	return read
}
