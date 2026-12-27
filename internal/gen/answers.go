package gen

import (
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const problemName = "Problem"

func problemSchema() object {
	return objectSchema(ordered{
		{"code", object{"type": typeString}},
		{"params", object{"type": typeObject}},
		{"write", object{"type": "integer"}},
	}, []string{"code"}, false)
}

// includedSchema is the records pointed at, by table then id.
func includedSchema() object {
	records := object{"type": typeObject, "additionalProperties": object{"type": typeObject}}
	return object{"type": typeObject, "additionalProperties": records}
}

func pageSchema(record object) object {
	return objectSchema(ordered{
		{"items", object{"type": "array", "items": record}},
		{"next", object{"type": []any{typeString, typeNull}}},
		{"included", includedSchema()},
	}, []string{"items", "next"}, false)
}

// itemSchema is the answer of one record; a read alone includes what it points at.
func itemSchema(record object, read bool) object {
	properties := ordered{{"item", record}}
	if read {
		properties = append(properties, member{"included", includedSchema()})
	}
	return objectSchema(properties, []string{"item"}, false)
}

func batchWrite(op string, keys, required []string) object {
	all := map[string]object{
		"table":              {"type": typeString},
		schema.ColumnID:      {"type": typeString},
		schema.ColumnVersion: versionSchema(),
		"values":             {"type": typeObject},
	}
	properties := ordered{{"op", object{"const": op}}}
	for _, key := range keys {
		properties = append(properties, member{key, all[key]})
	}
	return objectSchema(properties, append([]string{"op"}, required...), true)
}

func batchSchema() object {
	update := []string{"table", schema.ColumnID, schema.ColumnVersion, "values"}
	remove := []string{"table", schema.ColumnID, schema.ColumnVersion}
	writes := object{"type": "array", "minItems": 1, "maxItems": rules.MaxBatchWrites, "items": object{"oneOf": []object{
		batchWrite("create", []string{"table", schema.ColumnID, "values"}, []string{"table", "values"}),
		batchWrite("update", update, update),
		batchWrite("delete", remove, remove),
	}}}
	return objectSchema(ordered{{"writes", writes}}, []string{"writes"}, true)
}

func batchAnswerSchema() object {
	items := object{"type": "array", "items": object{"type": []any{typeObject, typeNull}}}
	return objectSchema(ordered{{"items", items}}, []string{"items"}, false)
}
