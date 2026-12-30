package schema

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Existing is a table in place: its schema, what the database declares and the fields its rules
// describe. Opaque says its SQL holds what would not be written back.
type Existing struct {
	Table     *Table
	Columns   []Column
	Indexes   []Index
	Described []string
	Opaque    bool
}

func (e Existing) column(name string) Column {
	for _, column := range e.Columns {
		if column.Name == name {
			return column
		}
	}
	return Column{}
}

// Definition describes the table as it is.
func (e Existing) Definition() Definition {
	definition := Definition{Fields: []FieldDefinition{}, Indexes: []IndexDefinition{}, API: e.Table.API,
		Roles: map[string]Right{}, Realtime: e.Table.Realtime}
	maps.Copy(definition.Roles, e.Table.Roles)
	for _, field := range e.Table.Fields {
		described := describeField(field)
		if sql := e.column(field.Name).Default; sql != "" {
			described.Default = defaultValue(field, sql)
		}
		definition.Fields = append(definition.Fields, described)
	}
	for _, index := range e.Indexes {
		if listedIndex(index) {
			definition.Indexes = append(definition.Indexes,
				IndexDefinition{Fields: slices.Clone(index.Columns), Unique: index.Unique})
		}
	}
	if public := e.Table.Public; public != nil {
		definition.Public = describePublic(e.Table, public)
	}
	return definition
}

// plainIndex reports an index a rebuild writes back as it is.
func plainIndex(index Index) bool {
	return !index.Special && wholeIndex(index)
}

// wholeIndex reports an index over every record of columns alone.
func wholeIndex(index Index) bool {
	return !index.Partial && !slices.Contains(index.Columns, "")
}

// listedIndex leaves out what the unique of a field says, and what a definition cannot say.
func listedIndex(index Index) bool {
	if !plainIndex(index) {
		return false
	}
	if !index.Unique || len(index.Columns) != 1 {
		return true
	}
	return index.Declared && slices.Contains(SystemColumns, index.Columns[0])
}

func describeField(field *Field) FieldDefinition {
	described := FieldDefinition{Name: field.Name, Type: field.Type, Required: field.Required, Unique: field.Unique,
		Pattern: field.Pattern, Min: field.Min, Max: field.Max, Accept: slices.Clone(field.Accept), Shape: field.Shape}
	if field.SRID != 0 {
		srid := float64(field.SRID)
		described.SRID = &srid
	}
	if !field.Type.HoldsFiles() {
		described.Table, described.OnDelete = field.Target, field.OnDelete
	}
	for _, value := range field.Values {
		described.Values = append(described.Values, field.Serve(value))
	}
	return described
}

func describePublic(table *Table, public *Public) *PublicDefinition {
	described := &PublicDefinition{Fields: append([]string{}, public.Fields...), Where: map[string]any{}}
	for name, stored := range public.Where {
		described.Where[name] = table.Field(name).Serve(stored)
	}
	return described
}

// wholeLiteral is one quoted text or one signed number, and nothing more.
var wholeLiteral = regexp.MustCompile(`^(?:'(?:[^']|'')*'|[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)$`)

// defaultValue reads the literal of a default; an expression is given as its SQL.
func defaultValue(field *Field, sql string) any {
	if !wholeLiteral.MatchString(sql) {
		return sql
	}
	if sql[0] == '\'' {
		return field.Serve(strings.ReplaceAll(sql[1:len(sql)-1], "''", "'"))
	}
	if integer, err := strconv.ParseInt(sql, 10, 64); err == nil {
		return field.Serve(integer)
	}
	if number, err := strconv.ParseFloat(sql, 64); err == nil {
		return number
	}
	return sql
}

// canonical writes a value of a field one way, whatever way it was given.
func canonical(field *Field, given any) any {
	stored, ok := literal(field.Type, given)
	if !ok {
		return given
	}
	return field.Serve(stored)
}

const sqlNull = "NULL"

// sqlLiteral writes a stored value in a statement.
func sqlLiteral(stored any) string {
	switch v := stored.(type) {
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		text := strconv.FormatFloat(v, 'g', -1, 64)
		if !strings.ContainsAny(text, ".e") {
			text += ".0"
		}
		return text
	case string:
		return "'" + strings.ReplaceAll(v, "'", "''") + "'"
	default:
		return sqlNull
	}
}
