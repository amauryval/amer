package gen

import (
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// writableTables are the tables who may write, with the fields a write gives.
func writableTables(s *schema.Schema, who rules.Who) []visible {
	var tables []visible
	for _, name := range tableNames(s) {
		table := s.Tables[name]
		if !table.API || !rules.Writes(who, table) || !writable(table) {
			continue
		}
		fields := slices.DeleteFunc(slices.Clone(table.Fields),
			func(field *schema.Field) bool { return !field.Served() || system(field) })
		tables = append(tables, visible{name, fields})
	}
	return tables
}

// allowedTables are those who may write by one operation.
func allowedTables(s *schema.Schema, who rules.Who, operation string) []string {
	var names []string
	for _, table := range writableTables(s, who) {
		if s.Tables[table.name].Allowing(operation) {
			names = append(names, table.name)
		}
	}
	return names
}

// createMembers types what a create takes: a field with a default, or not required, may be left out.
func createMembers(table visible) []string {
	lines := []string{schema.ColumnID + "?: string"}
	for _, field := range table.fields {
		name, typed := key(field.Name), valueType(field)
		if !field.Required || field.HasDefault {
			name += "?"
		}
		if nullable(field) {
			typed += " | null"
		}
		lines = append(lines, name+": "+typed)
	}
	return lines
}
