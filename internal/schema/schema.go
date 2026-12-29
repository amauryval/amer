// Package schema describes the tables of an instance, their fields and channels, read from the
// database, and checks the values written to them.
package schema

import "strings"

// The columns every record has; the engine sets them, _rowid being its internal key.
const (
	ColumnRowID     = "_rowid"
	ColumnID        = "id"
	ColumnCreatedAt = "created_at"
	ColumnUpdatedAt = "updated_at"
	ColumnVersion   = "_version"
)

// SystemColumns are the columns a caller describes no field for.
var SystemColumns = []string{ColumnRowID, ColumnID, ColumnCreatedAt, ColumnUpdatedAt, ColumnVersion}

// Column is one column of a table as the database declares it.
type Column struct {
	Name       string
	Declared   string
	NotNull    bool
	HasDefault bool
	Default    string // the SQL of its default, "" when none
	Unique     bool
	References string // the table whose id it references, "" otherwise
}

// Schema is the description of the tables and of the functions opened; it is never changed once built.
type Schema struct {
	Tables    map[string]*Table
	Functions map[string]FunctionAccess // those opened to someone
	Versions  []Version                 // the frozen ones of the API, by number
	// LastVersion is the number of the last version ever frozen, deleted ones included.
	LastVersion int
	// APIs are the named ones, each with its versions by number, the last one its current.
	APIs map[string][]Version
	// Numbers is the last number of each named API ever made, deleted ones included.
	Numbers    map[string]int
	Deprecated bool // a contract of a deprecated version
}

// Table is one table: its fields without the system columns, and the channels it is served on.
type Table struct {
	Name   string
	Fields []*Field
	API    bool
	Public *Public
	// Roles is what each role, by its name at the provider, may do.
	Roles    map[string]Right
	Realtime bool
	// Allows are the operations the API allows on the table, nil for all of them: the main one, or
	// the version of a contract.
	Allows []string
	byName map[string]*Field
}

// Public is what a visitor may read of a table.
type Public struct {
	Fields []string
	Where  map[string]any // by field, in stored form
}

// Field returns the field of that name, nil when the table has none.
func (t *Table) Field(name string) *Field {
	return t.byName[name]
}

func (t *Table) add(field *Field) {
	t.Fields = append(t.Fields, field)
	t.byName[field.Name] = field
}

// LinkTable names the table holding a list of relations.
func LinkTable(table, field string) string {
	return "_rel_" + table + "_" + field
}

// Index is one index of a table as the database declares it; an expression is a column "".
type Index struct {
	Name     string
	Columns  []string
	Unique   bool
	Partial  bool
	Special  bool // a column descending, or compared another way than byte by byte
	Declared bool // made by CREATE INDEX, which DROP INDEX may withdraw
}

// Quote writes a name as an identifier of SQL.
func Quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
