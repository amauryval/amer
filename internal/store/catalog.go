package store

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// catalog is all the store holds of the schema; it is never changed once built.
type catalog struct {
	schema  *schema.Schema
	tables  map[string]*table
	files   *table // the engine's, which no write by name reaches
	version int
	// existing describes each table as a change of the schema starts from it.
	existing map[string]schema.Existing
}

// table is what the writes of one table need, prepared once.
type table struct {
	name     string
	def      *schema.Table
	columns  []string
	query    string
	lists    []*list
	pointers []pointer
	uniques  []uniqueIndex
}

type list struct {
	field                                 *schema.Field
	selectQuery, deleteQuery, insertQuery string
}

// pointer is one relation pointing at a table.
type pointer struct {
	from  *table
	field *schema.Field
	query string // the ids of the records of from pointing at one record
}

func loadCatalog(ctx context.Context, db querier) (*catalog, error) {
	current, err := resolveSchema(ctx, db)
	if err != nil {
		return nil, err
	}
	c := newCatalog(current.schema, current.columns)
	if c.version, err = readSchemaVersion(ctx, db); err != nil {
		return nil, err
	}
	if c.existing, err = describeExisting(ctx, db, current); err != nil {
		return nil, err
	}
	for name, existing := range c.existing {
		c.tables[name].uniques = uniqueIndexes(existing)
	}
	return c, nil
}

func newCatalog(current *schema.Schema, columns map[string][]schema.Column) *catalog {
	c := &catalog{schema: current, tables: map[string]*table{}}
	for name, def := range current.Tables {
		c.tables[name] = newTable(def, columns[name])
	}
	c.files = newFilesTable()
	for _, name := range slices.Sorted(maps.Keys(c.tables)) {
		c.point(c.tables[name])
	}
	return c
}

func newTable(def *schema.Table, columns []schema.Column) *table {
	t := &table{name: def.Name, def: def}
	var selected []string
	for _, column := range columns {
		if column.Name != columnRowID {
			t.columns = append(t.columns, column.Name)
			// The unary plus keeps the driver from converting by declared type.
			selected = append(selected, "+"+quote(column.Name))
		}
	}
	t.query = "SELECT " + strings.Join(selected, ", ") + " FROM " + quote(t.name) + " WHERE id = ?"
	for _, field := range def.Fields {
		if field.Type.IsList() {
			link := quote(schema.LinkTable(t.name, field.Name))
			t.lists = append(t.lists, &list{
				field:       field,
				selectQuery: "SELECT target FROM " + link + " WHERE record = ? ORDER BY position",
				deleteQuery: "DELETE FROM " + link + " WHERE record = ?",
				insertQuery: "INSERT INTO " + link + " (record, position, target) VALUES (?, ?, ?)",
			})
		}
	}
	return t
}

func newFilesTable() *table {
	def := schema.FileRecords()
	var columns []schema.Column
	for _, name := range schema.SystemColumns {
		columns = append(columns, schema.Column{Name: name})
	}
	for _, field := range def.Fields {
		columns = append(columns, schema.Column{Name: field.Name})
	}
	return newTable(def, columns)
}

// target is the table a field points at.
func (c *catalog) target(name string) *table {
	if name == schema.FilesTable {
		return c.files
	}
	return c.tables[name]
}

// point registers the relations of a table on the tables they point at.
func (c *catalog) point(from *table) {
	for _, field := range from.def.Fields {
		if field.Target == "" {
			continue
		}
		query := "SELECT id FROM " + quote(from.name) + " WHERE " + quote(field.Name) + " = ?"
		if field.Type.IsList() {
			query = "SELECT record FROM " + quote(schema.LinkTable(from.name, field.Name)) + " WHERE target = ?"
		}
		if target := c.target(field.Target); target != nil {
			target.pointers = append(target.pointers, pointer{from: from, field: field, query: query})
		}
	}
}

// composite reports whether a write of the table may take several statements.
func (t *table) composite() bool {
	return len(t.lists) > 0 || len(t.pointers) > 0
}
