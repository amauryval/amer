package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Resolve_Columns(t *testing.T) {
	cases := []struct {
		name       string
		column     Column
		wantType   Type
		wantServed bool
		wantTarget string
		wantOnDel  OnDelete
	}{
		{name: "a TEXT column is text", column: Column{Name: "title", Declared: "TEXT"}, wantType: Text, wantServed: true},
		{name: "an INTEGER column is integer", column: Column{Name: "count", Declared: "INTEGER"}, wantType: Integer, wantServed: true},
		{name: "a REAL column is decimal", column: Column{Name: "amount", Declared: "REAL"}, wantType: Decimal, wantServed: true},
		{name: "a TEXT column referencing a table is a relation refusing deletes", column: Column{Name: "parent_id", Declared: "TEXT", References: "parents"},
			wantType: Relation, wantServed: true, wantTarget: "parents", wantOnDel: Refuse},
		{name: "a BLOB column is known but not served", column: Column{Name: "blob", Declared: "BLOB"}, wantType: "", wantServed: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := setupField(t, c.column.Name, []Column{c.column}, "")
			require.NotNil(t, field)
			assert.Equal(t, c.wantType, field.Type)
			assert.Equal(t, c.wantServed, field.Served())
			assert.Equal(t, c.wantTarget, field.Target)
			assert.Equal(t, c.wantOnDel, field.OnDelete)
		})
	}
}

func Test_Resolve_Refused(t *testing.T) {
	cases := []struct {
		name    string
		block   string
		wantErr string
	}{
		{name: "a table with rules but no table", block: `{"tables":{"ghost":{"fields":{"x":{"type":"text"}}}}}`,
			wantErr: `table "ghost": no such table`},
		{name: "a field that is no column", block: `{"tables":{"items":{"fields":{"nope":{"type":"text"}}}}}`,
			wantErr: `table "items", field "nope": no such column`},
		{name: "a type not fitting the column", block: `{"tables":{"items":{"fields":{"title":{"type":"integer"}}}}}`,
			wantErr: `table "items", field "title": the type integer does not fit a column declared "TEXT"`},
		{name: "a relation on a column referencing nothing", block: `{"tables":{"items":{"fields":{"note":{"type":"relation","table":"parents"}}}}}`,
			wantErr: `table "items", field "note": a relation is a column referencing the id of a table`},
		{name: "a text on a referencing column", block: `{"tables":{"items":{"fields":{"parent_id":{"type":"text"}}}}}`,
			wantErr: `table "items", field "parent_id": a relation is a column referencing the id of a table`},
		{name: "a relation naming another table than its reference", block: `{"tables":{"items":{"fields":{"parent_id":{"type":"relation","table":"a"}}}}}`,
			wantErr: `table "items", field "parent_id": the column references the table "parents", which the field must name`},
		{name: "an invalid pattern", block: `{"tables":{"items":{"fields":{"title":{"type":"text","pattern":"("}}}}}`,
			wantErr: `table "items", field "title": invalid pattern`},
		{name: "a min greater than the max", block: `{"tables":{"items":{"fields":{"count":{"type":"integer","min":5,"max":1}}}}}`,
			wantErr: `table "items", field "count": min is greater than max`},
		{name: "empty values", block: `{"tables":{"items":{"fields":{"title":{"type":"text","values":[]}}}}}`,
			wantErr: `table "items", field "title": no allowed value`},
		{name: "values of the wrong type", block: `{"tables":{"items":{"fields":{"count":{"type":"integer","values":["x"]}}}}}`,
			wantErr: `table "items", field "count": the value x is not of the type integer`},
		{name: "an option the type does not take", block: `{"tables":{"items":{"fields":{"count":{"type":"integer","pattern":"a"}}}}}`,
			wantErr: `table "items", field "count": the type integer takes no pattern`},
		{name: "an unknown on_delete", block: `{"tables":{"items":{"fields":{"parent_id":{"type":"relation","table":"parents","on_delete":"drop"}}}}}`,
			wantErr: `table "items", field "parent_id": unknown on_delete "drop"`},
		{name: "empty on a NOT NULL relation", block: `{"tables":{"items":{"fields":{"owner_id":{"type":"relation","table":"parents","on_delete":"empty"}}}}}`,
			wantErr: `table "items", field "owner_id": on_delete empty on a required relation`},
		{name: "a where on an unknown field", block: `{"tables":{"items":{"public":{"where":{"nope":"x"}}}}}`,
			wantErr: `table "items", public: where, field "nope": no such field`},
		{name: "a where on a json field", block: `{"tables":{"items":{"fields":{"data":{"type":"json"}},"public":{"where":{"data":"x"}}}}}`,
			wantErr: `table "items", public: where, field "data": this field cannot be filtered on`},
		{name: "a where on a list", block: `{"tables":{"items":{"fields":{"tags":{"type":"relations","table":"parents"}},"public":{"where":{"tags":["x"]}}}}}`,
			wantErr: `table "items", public: where, field "tags": this field cannot be filtered on`},
		{name: "a where on an unserved column", block: `{"tables":{"items":{"public":{"where":{"blob":"x"}}}}}`,
			wantErr: `table "items", public: where, field "blob": this field cannot be filtered on`},
		{name: "a where on a system column", block: `{"tables":{"items":{"public":{"where":{"created_at":"x"}}}}}`,
			wantErr: `table "items", public: where, field "created_at": no such field`},
		{name: "a where with null", block: `{"tables":{"items":{"public":{"where":{"title":null}}}}}`,
			wantErr: `table "items", public: where, field "title": the value <nil> is not of the type text`},
		{name: "a where with a value of another type", block: `{"tables":{"items":{"public":{"where":{"count":"x"}}}}}`,
			wantErr: `table "items", public: where, field "count": the value x is not of the type integer`},
		{name: "a public field that is unknown", block: `{"tables":{"items":{"public":{"fields":["nope"]}}}}`,
			wantErr: `table "items", public: field "nope": no such field`},
		{name: "a public field that is unserved", block: `{"tables":{"items":{"public":{"fields":["blob"]}}}}`,
			wantErr: `table "items", public: field "blob": no such field`},
		{name: "a list named as a column", block: `{"tables":{"items":{"fields":{"title":{"type":"relations","table":"parents"}}}}}`,
			wantErr: `table "items", field "title": the type relations does not fit a column declared "TEXT"`},
		{name: "two lists taking one link name", block: `{"tables":{"a_b":{"fields":{"c":{"type":"relations","table":"parents"}}},"a":{"fields":{"b_c":{"type":"relations","table":"parents"}}}}}`,
			wantErr: `table "a_b", field "c": another list takes the name _rel_a_b_c`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Resolve(setupRules(t, c.block), setupItemsColumns())
			assert.ErrorContains(t, err, c.wantErr)
		})
	}
}

func Test_claimTables(t *testing.T) {
	geometry := func(name string) *Field { return &Field{Name: name, Type: Geometry} }
	cases := []struct {
		name    string
		tables  []*Table
		wantErr string
	}{
		{name: "two geometries of distinct names", tables: []*Table{{Name: "items", Fields: []*Field{geometry("g"), geometry("h")}}}},
		{name: "two geometries whose names differ by case", tables: []*Table{{Name: "items", Fields: []*Field{geometry("g"), geometry("G")}}},
			wantErr: `table "items", field "G": another geometry takes the name _box_items.g.`},
		{name: "a geometry of a table whose name is another's by case", tables: []*Table{
			{Name: "Items", Fields: []*Field{geometry("g")}}, {Name: "items", Fields: []*Field{geometry("g")}}},
			wantErr: `table "items", field "g": another geometry takes the name _box_items.g.`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			claimed := map[string]bool{}
			var err error
			for _, table := range c.tables {
				if err = claimTables(claimed, table); err != nil {
					break
				}
			}
			if c.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, c.wantErr)
		})
	}
}

func Test_Resolve_Public(t *testing.T) {
	cases := []struct {
		name       string
		block      string
		wantFields []string
		wantWhere  map[string]any
	}{
		{name: "system columns are listed", block: `{"tables":{"items":{"public":{"fields":["id","created_at","updated_at","_version"]}}}}`,
			wantFields: []string{"id", "created_at", "updated_at", "_version"}, wantWhere: map[string]any{}},
		{name: "a served field is listed", block: `{"tables":{"items":{"public":{"fields":["title"]}}}}`,
			wantFields: []string{"title"}, wantWhere: map[string]any{}},
		{name: "a where is kept in stored form", block: `{"tables":{"items":{"public":{"where":{"count":3}}}}}`,
			wantFields: nil, wantWhere: map[string]any{"count": int64(3)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupSchema(t, setupItemsColumns(), c.block)
			require.NotNil(t, s.Tables["items"].Public)
			assert.Equal(t, c.wantFields, s.Tables["items"].Public.Fields)
			assert.Equal(t, c.wantWhere, s.Tables["items"].Public.Where)
		})
	}
}
