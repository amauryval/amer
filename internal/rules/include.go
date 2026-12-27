package rules

import (
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// included reads the relations asked for, each a visible field.
func (v *View) included(texts []string, p *schema.Problems) []*schema.Field {
	if len(texts) == 0 {
		return nil
	}
	var fields []*schema.Field
	for _, name := range strings.Split(texts[0], ",") {
		field := v.byName[name]
		if field == nil || field.Type != schema.Relation && field.Type != schema.Relations {
			p.Unknown(paramInclude)
			continue
		}
		if !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	return fields
}

// Pointed returns the ids the relations of the records point at, by table, each once.
func Pointed(fields []*schema.Field, records []map[string]any) map[string][]string {
	pointed, seen := map[string][]string{}, map[[2]string]bool{}
	for _, field := range fields {
		for _, record := range records {
			for _, id := range ids(record[field.Name]) {
				if key := [2]string{field.Target, id}; !seen[key] {
					seen[key] = true
					pointed[field.Target] = append(pointed[field.Target], id)
				}
			}
		}
	}
	return pointed
}

func ids(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []string:
		return v
	default:
		return nil
	}
}
