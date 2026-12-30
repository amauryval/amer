// Package rules turns what a caller may read, and what they ask, into parameterised SQL.
package rules

import (
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// View is what one caller reads of one table: its fields and the records open to them.
type View struct {
	table  string
	fields []*schema.Field // the columns of a row, in order
	byName map[string]*schema.Field
	where  []clause
	wkt    bool               // whether its records give their geometries as WKT
	to     *schema.Projection // what its records give to be converted, nil for nothing
}

var systemColumns = []string{schema.ColumnID, schema.ColumnCreatedAt, schema.ColumnUpdatedAt, schema.ColumnVersion}

// Read returns what the caller reads of the table, false when it does not exist for them.
func Read(s *schema.Schema, name string, who Who) (*View, bool) {
	table := s.Tables[name]
	if table == nil {
		return nil, false
	}
	open, whole := reads(table, who)
	if !open {
		return nil, false
	}
	v := &View{table: name, byName: map[string]*schema.Field{}}
	shown := func(field string) bool {
		return whole || field == schema.ColumnID || slices.Contains(table.Public.Fields, field)
	}
	for _, column := range systemColumns {
		if shown(column) {
			v.add(schema.SystemField(column))
		}
	}
	for _, field := range table.Fields {
		if field.Served() && shown(field.Name) {
			v.add(field)
		}
	}
	if !whole {
		v.where = publicWhere(table.Public)
	}
	return v, true
}

// reads reports whether something of the table exists for who, and whether all of it does.
func reads(table *schema.Table, who Who) (open, whole bool) {
	whole = who.whole(table)
	return whole || table.API && table.Public != nil, whole
}

func (v *View) add(field *schema.Field) {
	v.fields = append(v.fields, field)
	v.byName[field.Name] = field
}

// Fields returns the fields the view shows, in order.
func (v *View) Fields() []*schema.Field {
	return slices.Clone(v.fields)
}

// Has reports whether the view shows the field.
func (v *View) Has(name string) bool {
	_, shown := v.byName[name]
	return shown
}

// Only keeps of a record the fields the view shows.
func (v *View) Only(record map[string]any) map[string]any {
	kept := make(map[string]any, len(v.fields))
	for _, field := range v.fields {
		kept[field.Name] = record[field.Name]
	}
	return kept
}

// publicWhere compares exactly, whatever the collation of a column, as isPublic does.
func publicWhere(public *schema.Public) []clause {
	var where []clause
	for column, value := range public.Where {
		where = append(where, clause{sql: schema.Quote(column) + " COLLATE BINARY IS ?", args: []any{value}})
	}
	sortClauses(where)
	return where
}
