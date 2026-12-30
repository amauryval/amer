package schema

import (
	"encoding/json"
	"errors"
	"fmt"
)

func decodeTable(data json.RawMessage) (tableBlock, error) {
	var table tableBlock
	keys, err := object(data, "fields", "api", "public", "roles", "realtime", "allows")
	if err != nil {
		return table, err
	}
	parts := []struct {
		key    string
		into   **entry
		decode func(said *entry, raw json.RawMessage) error
	}{
		{"fields", &table.fields, func(said *entry, raw json.RawMessage) (err error) {
			said.fields, err = each(raw, "field", decodeField)
			return err
		}},
		{"api", &table.api, func(said *entry, _ json.RawMessage) error { return value(keys, "api", &said.api) }},
		{"public", &table.public, func(said *entry, raw json.RawMessage) (err error) {
			said.public, err = decodePublic(raw)
			return err
		}},
		{"roles", &table.roles, func(said *entry, raw json.RawMessage) (err error) {
			said.roles, err = decodeRoles(raw)
			return err
		}},
		{"realtime", &table.realtime, func(said *entry, _ json.RawMessage) error {
			return value(keys, "realtime", &said.realtime)
		}},
		{"allows", &table.allows, func(said *entry, _ json.RawMessage) (err error) {
			said.allows, err = decodeAllows(keys)
			return err
		}},
	}
	for _, part := range parts {
		raw, set := keys[part.key]
		if !set {
			continue
		}
		// A key said as null is an entry that says nothing: what it holds is withdrawn.
		*part.into = &entry{}
		if isNull(raw) {
			continue
		}
		if err := part.decode(*part.into, raw); err != nil {
			return table, err
		}
	}
	return table, nil
}

func decodeAllows(keys map[string]json.RawMessage) ([]string, error) {
	var allows []string
	if err := value(keys, "allows", &allows); err != nil {
		return nil, err
	}
	c := &checker{}
	c.allows("allows", allows)
	return orderedOperations(allows), c.first()
}

func decodeRoles(data json.RawMessage) (map[string]Right, error) {
	var roles map[string]Right
	if err := decode(data, &roles); err != nil {
		return nil, fmt.Errorf("roles: %w", err)
	}
	c := &checker{}
	checkRoles(c, roles, "")
	return roles, c.first()
}

func decodeField(data json.RawMessage) (fieldBlock, error) {
	var field fieldBlock
	keys, err := object(data, "type", "pattern", "min", "max", "values", "table", "on_delete", "accept",
		"shape", "srid", "was")
	if err != nil {
		return field, err
	}
	targets := map[string]any{
		"type": &field.typ, "pattern": &field.pattern, "min": &field.min, "max": &field.max,
		"values": &field.values, "table": &field.target, "on_delete": &field.onDelete, "accept": &field.accept,
		"shape": &field.shape, "srid": &field.srid, "was": &field.was,
	}
	for key, target := range targets {
		if err := value(keys, key, target); err != nil {
			return field, err
		}
	}
	if _, known := kinds[field.typ]; !known || field.typ == "" {
		return field, fmt.Errorf("unknown type %q", field.typ)
	}
	if field.was != nil && !field.typ.IsList() {
		return field, errors.New("only a list says its former name: a column is renamed in SQL")
	}
	return field, nil
}

func decodePublic(data json.RawMessage) (*publicBlock, error) {
	keys, err := object(data, "fields", "where")
	if err != nil {
		return nil, fmt.Errorf("public: %w", err)
	}
	public := &publicBlock{}
	if err := value(keys, "fields", &public.fields); err != nil {
		return nil, fmt.Errorf("public: %w", err)
	}
	if err := value(keys, "where", &public.where); err != nil {
		return nil, fmt.Errorf("public: %w", err)
	}
	return public, nil
}
