package gen

import (
	"strings"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func pathParameter(name string) object {
	return object{"name": name, "in": "path", "required": true, "schema": object{"type": "string"}}
}

func queryParameter(name string, schema object) object {
	return object{"name": name, "in": "query", "schema": schema}
}

// listParameter is a parameter written as several values, apart or separated by commas.
func listParameter(name string, items object, explode bool) object {
	parameter := queryParameter(name, object{"type": "array", "items": items})
	parameter["style"], parameter["explode"] = "form", explode
	return parameter
}

// readParameters are those of the read of one record.
func readParameters(fields []*schema.Field, located bool) []object {
	var relations []string
	for _, field := range fields {
		if field.Target != "" {
			relations = append(relations, field.Name)
		}
	}
	parameters := []object{queryParameter(rules.ParamAs,
		object{"type": "string", "enum": []string{rules.AsAdmin, rules.AsUser, rules.AsVisitor}})}
	if len(relations) > 0 {
		items := object{"type": "string", "enum": relations}
		parameters = append(parameters, listParameter(rules.ParamInclude, items, false))
	}
	if located {
		parameters = append(parameters, queryParameter(rules.ParamGeometry, object{"type": "string",
			"enum": []string{rules.GeometryAsGeoJSON, rules.GeometryAsWKT}, "default": rules.GeometryAsGeoJSON}),
			queryParameter(rules.ParamSRID, object{"type": "integer", "minimum": 1, "maximum": 999999}))
	}
	return parameters
}

func listParameters(fields []*schema.Field, located bool) []object {
	most := rules.MaxLimit
	if holdsGeometry(fields) {
		most = rules.MaxBoxLimit
	}
	parameters := append([]object{
		queryParameter(rules.ParamLimit, object{"type": "integer", "minimum": 1,
			"maximum": most, "default": rules.DefaultLimit}),
		queryParameter(rules.ParamCursor, object{"type": "string"}),
	}, readParameters(fields, located)...)
	var sorts []string
	for _, field := range fields {
		if rules.Sortable(field) && !strings.ContainsAny(field.Name, ",") {
			sorts = append(sorts, field.Name, "-"+field.Name)
		}
	}
	parameters = append(parameters, listParameter(rules.ParamSort, object{"type": "string", "enum": sorts}, false))
	parameters = append(parameters, searchParameters(fields)...)
	for _, field := range fields {
		for _, filter := range rules.Filters(field) {
			if filter.Box {
				parameters = append(parameters, boxParameter(filter.Param))
				continue
			}
			if filter.Several {
				parameters = append(parameters, listParameter(filter.Param, filterSchema(filter.Value), true))
				continue
			}
			parameters = append(parameters, queryParameter(filter.Param, filterSchema(filter.Value)))
		}
	}
	return parameters
}

// boxParameter is a rectangle, its four numbers separated by commas.
func boxParameter(name string) object {
	parameter := listParameter(name, object{"type": "number"}, false)
	parameter["schema"] = object{"type": typeArray, "items": object{"type": "number"}, "minItems": 4, "maxItems": 4}
	return parameter
}

// searchParameters are those of a list of a table holding a text.
func searchParameters(fields []*schema.Field) []object {
	var texts []string
	for _, field := range fields {
		if rules.Searchable(field) && !strings.ContainsAny(field.Name, ",") {
			texts = append(texts, field.Name)
		}
	}
	if len(texts) == 0 {
		return nil
	}
	return []object{
		queryParameter(rules.ParamSearch, object{"type": "string"}),
		listParameter(rules.ParamSearchIn, object{"type": "string", "enum": texts}, false),
	}
}

// filterSchema types a value of a filter, which the constraints of the field do not bind.
func filterSchema(field *schema.Field) object {
	described := typeSchema(field)
	if field.Type == schema.Instant {
		// A day stands for its first instant.
		delete(described, "format")
		described["anyOf"] = []object{{"format": "date-time"}, {"format": "date"}}
	}
	return described
}
