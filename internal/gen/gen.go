// Package gen writes the contract of the tables of a schema: its OpenAPI description and its
// TypeScript client. The same schema gives the same text.
package gen

import (
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

func tableNames(s *schema.Schema) []string {
	return slices.Sorted(maps.Keys(s.Tables))
}

func functionNames(s *schema.Schema) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(s.Functions)),
		func(name string) bool { return !s.Functions[name].Public })
}

func system(field *schema.Field) bool {
	return slices.Contains(schema.SystemColumns, field.Name)
}
