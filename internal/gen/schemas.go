package gen

import (
	"math"

	"github.com/amauryval/amer/internal/schema"
)

const (
	typeNull   = "null"
	typeObject = "object"
	typeString = "string"
)

func typeSchema(field *schema.Field) object {
	switch field.Type {
	case schema.Integer:
		return object{"type": "integer"}
	case schema.Decimal:
		return object{"type": "number"}
	case schema.Boolean:
		return object{"type": "boolean"}
	case schema.Date:
		return object{"type": typeString, "format": "date"}
	case schema.Instant:
		return object{"type": typeString, "format": "date-time"}
	case schema.JSON:
		return object{}
	case schema.Relations, schema.Files:
		return object{"type": "array", "items": object{"type": typeString}, "uniqueItems": true}
	default:
		return object{"type": typeString}
	}
}

// nullable reports whether a record may hold no value of the field; a list is empty instead.
func nullable(field *schema.Field) bool {
	return !field.Required && !field.Type.IsList() && field.Type != schema.JSON
}

// valueSchema says of a value of a field all OpenAPI can.
func valueSchema(field *schema.Field) object {
	if field.Type == schema.Geometry {
		return geometrySchema(field)
	}
	described := typeSchema(field)
	if pattern := field.Regexp(); pattern != "" {
		described["pattern"] = pattern
	}
	bounds(described, field)
	if field.Values != nil {
		values := make([]any, 0, len(field.Values)+1)
		for _, value := range field.Values {
			values = append(values, field.Serve(value))
		}
		if nullable(field) {
			values = append(values, nil)
		}
		described["enum"] = values
	}
	if nullable(field) {
		described["type"] = []any{described["type"], typeNull}
	}
	return described
}

func bounds(described object, field *schema.Field) {
	low, high := "minimum", "maximum"
	lowest, highest := func(n float64) any { return n }, func(n float64) any { return n }
	if field.Type == schema.Text {
		low, high = "minLength", "maxLength"
		lowest = func(n float64) any { return int64(max(0, math.Ceil(n))) }
		highest = func(n float64) any { return int64(max(0, math.Floor(n))) }
	}
	if field.Min != nil {
		described[low] = lowest(*field.Min)
	}
	if field.Max != nil {
		described[high] = highest(*field.Max)
	}
}

// objectSchema is an object of these properties; a body takes no other one.
func objectSchema(properties ordered, required []string, body bool) object {
	described := object{"type": typeObject, "properties": properties}
	if len(required) > 0 {
		described["required"] = required
	}
	if body {
		described["additionalProperties"] = false
	}
	return described
}

func recordSchema(fields []*schema.Field) object {
	return propertiesSchema(fields, valueSchema)
}

// propertiesSchema is a record whose values are described by describe.
func propertiesSchema(fields []*schema.Field, describe func(*schema.Field) object) object {
	var properties ordered
	var required []string
	for _, field := range fields {
		described := describe(field)
		if system(field) {
			described["readOnly"] = true
		}
		properties = append(properties, member{field.Name, described})
		required = append(required, field.Name)
	}
	return objectSchema(properties, required, false)
}

func createSchema(fields []*schema.Field) object {
	properties := ordered{{schema.ColumnID, object{"type": typeString}}}
	var required []string
	for _, field := range fields {
		if system(field) {
			continue
		}
		properties = append(properties, member{field.Name, valueSchema(field)})
		if field.Required && !field.HasDefault {
			required = append(required, field.Name)
		}
	}
	return objectSchema(properties, required, true)
}

func updateSchema(fields []*schema.Field) object {
	properties := ordered{{schema.ColumnVersion, versionSchema()}}
	for _, field := range fields {
		if !system(field) {
			properties = append(properties, member{field.Name, valueSchema(field)})
		}
	}
	return objectSchema(properties, []string{schema.ColumnVersion}, true)
}

func versionSchema() object {
	return object{"type": "integer", "minimum": 1}
}
