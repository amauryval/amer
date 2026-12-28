package schema

import (
	"encoding/json"
	"fmt"
)

// DecodeRules reads rules as Encode writes them.
func DecodeRules(data []byte) (*Rules, error) {
	block, err := DecodeBlock(data)
	if err != nil {
		return nil, err
	}
	rules := NewRules()
	rules.Apply(block)
	return rules, nil
}

// Encode writes the rules as JSON. A key withdrawn is written as such, so that it still wins over
// rules these are merged on; the former name of a list is left out.
func (r *Rules) Encode() (string, error) {
	tables := map[string]any{}
	for name, said := range r.tables {
		tables[name] = said.encoded()
	}
	functions := map[string]any{}
	for name, said := range r.functions {
		functions[name] = nil
		if said != nil {
			functions[name] = said.encoded()
		}
	}
	data, err := json.Marshal(map[string]any{"tables": tables, "functions": functions})
	if err != nil {
		return "", fmt.Errorf("write the rules: %w", err)
	}
	return string(data), nil
}

func (t tableBlock) encoded() map[string]any {
	keys := map[string]any{}
	if t.fields != nil {
		keys["fields"] = encodedFields(t.fields.fields)
	}
	if t.api != nil {
		keys["api"] = t.api.api
	}
	if t.public != nil {
		keys["public"] = t.public.public.encoded()
	}
	if t.roles != nil {
		keys["roles"] = t.roles.roles
	}
	if t.realtime != nil {
		keys["realtime"] = t.realtime.realtime
	}
	return keys
}

// encodedFields keeps nil, which withdraws the fields.
func encodedFields(fields map[string]fieldBlock) map[string]any {
	if fields == nil {
		return nil
	}
	encoded := map[string]any{}
	for name, field := range fields {
		encoded[name] = field.encoded()
	}
	return encoded
}

func (f fieldBlock) encoded() map[string]any {
	keys := map[string]any{"type": f.typ}
	setSaid(keys, "pattern", f.pattern)
	setSaid(keys, "min", f.min)
	setSaid(keys, "max", f.max)
	setSaid(keys, "table", f.target)
	setSaid(keys, "on_delete", f.onDelete)
	if f.accept != nil {
		keys["accept"] = f.accept
	}
	if f.values != nil {
		keys["values"] = f.values
	}
	return keys
}

func setSaid[T any](keys map[string]any, key string, value *T) {
	if value != nil {
		keys[key] = *value
	}
}

func (p *publicBlock) encoded() map[string]any {
	if p == nil {
		return nil
	}
	keys := map[string]any{}
	if p.fields != nil {
		keys["fields"] = p.fields
	}
	if p.where != nil {
		keys["where"] = p.where
	}
	return keys
}
