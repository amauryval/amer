package schema

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var listName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// Resolve builds the schema of the tables, given their columns, under the rules.
func Resolve(rules *Rules, columns map[string][]Column) (*Schema, error) {
	s := &Schema{Tables: map[string]*Table{}, Functions: map[string]FunctionAccess{}}
	for name, access := range rules.functions {
		if access != nil && access.Open() {
			s.Functions[name] = access.sorted()
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rules.tables)) {
		if _, known := columns[name]; !known && rules.tables[name].says() {
			return nil, fmt.Errorf("table %q: no such table", name)
		}
	}
	links := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(columns)) {
		table, err := resolveTable(name, columns, rules.tables[name])
		if err != nil {
			return nil, fmt.Errorf("table %q, %w", name, err)
		}
		if err := claimTables(links, table); err != nil {
			return nil, err
		}
		s.Tables[name] = table
	}
	return s, nil
}

// claimTables refuses two fields whose tables of the engine, of links or of boxes, would have one name.
func claimTables(claimed map[string]bool, table *Table) error {
	for _, field := range table.Fields {
		var name, kind string
		switch {
		case field.Type.IsList():
			name, kind = LinkTable(table.Name, field.Name), "list"
		case field.Type == Geometry:
			name, kind = BoxTable(table.Name, field.Name), "geometry"
		default:
			continue
		}
		name = strings.ToLower(name)
		if claimed[name] {
			return fmt.Errorf("table %q, field %q: another %s takes the name %s", table.Name, field.Name, kind, name)
		}
		claimed[name] = true
	}
	return nil
}

func resolveTable(name string, columns map[string][]Column, said tableBlock) (*Table, error) {
	table := &Table{Name: name, byName: map[string]*Field{}}
	var described map[string]fieldBlock
	if said.fields != nil {
		described = said.fields.fields
	}
	for _, column := range columns[name] {
		if slices.Contains(SystemColumns, column.Name) {
			continue
		}
		field, err := resolveColumn(column, described, columns)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", column.Name, err)
		}
		table.add(field)
	}
	for _, fieldName := range slices.Sorted(maps.Keys(described)) {
		if table.Field(fieldName) != nil {
			continue
		}
		field, err := resolveList(fieldName, described[fieldName], columns[name], columns)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", fieldName, err)
		}
		table.add(field)
	}
	if said.api != nil {
		table.API = said.api.api
	}
	if said.public != nil && said.public.public != nil {
		public, err := resolvePublic(table, said.public.public)
		if err != nil {
			return nil, fmt.Errorf("public: %w", err)
		}
		table.Public = public
	}
	if said.roles != nil {
		table.Roles = maps.Clone(said.roles.roles)
	}
	if said.realtime != nil {
		table.Realtime = said.realtime.realtime
	}
	if said.allows != nil {
		table.Allows = slices.Clone(said.allows.allows)
	}
	return table, nil
}

func resolveColumn(column Column, described map[string]fieldBlock, tables map[string][]Column) (*Field, error) {
	field := &Field{Name: column.Name, Required: column.NotNull, Unique: column.Unique, HasDefault: column.HasDefault}
	target := tableNamed(tables, column.References)
	said, isDescribed := described[column.Name]
	if !isDescribed {
		field.Type = typeOfColumn(column, target)
		if field.Type.IsReference() {
			field.Target, field.OnDelete = target, Refuse
		}
		return field, nil
	}
	field.Type = said.typ
	if kinds[said.typ].column != column.Declared {
		return nil, fmt.Errorf("the type %s does not fit a column declared %q", said.typ, column.Declared)
	}
	if said.typ.HoldsFiles() != (target == FilesTable) {
		return nil, errors.New("a file is a column referencing the id of _files, and such a column is a file")
	}
	if (said.typ == Relation) != (target != "" && target != FilesTable) {
		return nil, errors.New("a relation is a column referencing the id of a table, and such a column is a relation")
	}
	if said.typ == Relation && (said.target == nil || *said.target != target) {
		return nil, fmt.Errorf("the column references the table %q, which the field must name", target)
	}
	return field, constrain(field, said)
}

func typeOfColumn(column Column, target string) Type {
	switch column.Declared {
	case declaredText:
		if target == FilesTable {
			return File
		}
		if target != "" {
			return Relation
		}
		return Text
	case declaredInteger:
		return Integer
	case declaredReal:
		return Decimal
	default:
		return ""
	}
}

// tableNamed finds a table as SQLite does, without regard to case.
func tableNamed(tables map[string][]Column, name string) string {
	switch {
	case name == "":
		return ""
	case strings.EqualFold(name, FilesTable):
		return FilesTable
	}
	for existing := range tables {
		if strings.EqualFold(existing, name) {
			return existing
		}
	}
	return ""
}

// resolveList builds a described field having no column, which only a list may be.
func resolveList(name string, said fieldBlock, columns []Column, tables map[string][]Column) (*Field, error) {
	switch {
	case !said.typ.IsList():
		return nil, errors.New("no such column")
	case !listName.MatchString(name):
		return nil, errors.New("invalid name of a list")
	case slices.ContainsFunc(columns, func(c Column) bool { return strings.EqualFold(c.Name, name) }):
		return nil, errors.New("a list has no column")
	case said.typ == Relations && said.target == nil:
		return nil, errors.New("a list names its table")
	}
	if said.typ == Relations {
		if _, known := tables[*said.target]; !known {
			return nil, fmt.Errorf("no such table %q", *said.target)
		}
	}
	field := &Field{Name: name, Type: said.typ}
	return field, constrain(field, said)
}
