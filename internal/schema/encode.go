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
	tables, functions := encodedRules(r.tables, r.functions)
	data, err := json.Marshal(map[string]any{"tables": tables, "functions": functions})
	if err != nil {
		return "", fmt.Errorf("write the rules: %w", err)
	}
	return string(data), nil
}

func encodedRules(said map[string]tableBlock, access map[string]*FunctionAccess) (
	tables map[string]map[string]any, functions map[string]any,
) {
	tables, functions = map[string]map[string]any{}, map[string]any{}
	for name, table := range said {
		tables[name] = table.encoded()
	}
	for name, opened := range access {
		functions[name] = nil
		if opened != nil {
			functions[name] = opened.encoded()
		}
	}
	return tables, functions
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
	if t.allows != nil {
		keys["allows"] = t.allows.allows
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
	setSaid(keys, "shape", f.shape)
	setSaid(keys, "srid", f.srid)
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
