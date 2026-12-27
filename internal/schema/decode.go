package schema

import (
	"encoding/json"
	"errors"
	"fmt"
)

func decodeTable(data json.RawMessage) (tableBlock, error) {
	var table tableBlock
	keys, err := object(data, "fields", "api", "public", "roles", "realtime")
	if err != nil {
		return table, err
	}
	if raw, set := keys["fields"]; set {
		table.fields = &entry{}
		if !isNull(raw) {
			table.fields.fields, err = each(raw, "field", decodeField)
		}
	}
	if raw, set := keys["api"]; set && err == nil {
		table.api = &entry{}
		if !isNull(raw) {
			err = value(keys, "api", &table.api.api)
		}
	}
	if raw, set := keys["public"]; set && err == nil {
		table.public = &entry{}
		if !isNull(raw) {
			table.public.public, err = decodePublic(raw)
		}
	}
	if raw, set := keys["roles"]; set && err == nil {
		table.roles = &entry{}
		if !isNull(raw) {
			table.roles.roles, err = decodeRoles(raw)
		}
	}
	if raw, set := keys["realtime"]; set && err == nil {
		table.realtime = &entry{}
		if !isNull(raw) {
			err = value(keys, "realtime", &table.realtime.realtime)
		}
	}
	return table, err
}

func decodeRoles(data json.RawMessage) (map[string]Right, error) {
	var roles map[string]Right
	if err := decode(data, &roles); err != nil {
		return nil, fmt.Errorf("roles: %w", err)
	}
	c := &checker{}
	checkRoles(c, roles, "")
	if len(c.problems) > 0 {
		return nil, fmt.Errorf("%s: %s", c.problems[0].Path, c.problems[0].Code)
	}
	return roles, nil
}

func decodeField(data json.RawMessage) (fieldBlock, error) {
	var field fieldBlock
	keys, err := object(data, "type", "pattern", "min", "max", "values", "table", "on_delete", "was")
	if err != nil {
		return field, err
	}
	targets := map[string]any{
		"type": &field.typ, "pattern": &field.pattern, "min": &field.min, "max": &field.max,
		"values": &field.values, "table": &field.target, "on_delete": &field.onDelete, "was": &field.was,
	}
	for key, target := range targets {
		if err := value(keys, key, target); err != nil {
			return field, err
		}
	}
	if _, known := kinds[field.typ]; !known || field.typ == "" {
		return field, fmt.Errorf("unknown type %q", field.typ)
	}
	if field.was != nil && field.typ != Relations {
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
