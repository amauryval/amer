package gen

import (
	"net/url"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// tableRefs are the references to the schemas of one table.
type tableRefs struct {
	record, create, update object
	read                   object // the record a read may answer, the visitor's included
}

// table describes the routes of a table, those of the operations it allows.
func (d *document) table(s *schema.Schema, name string) {
	table := s.Tables[name]
	admin, _ := rules.Read(s, name, rules.Who{Administrator: true})
	fields := admin.Fields()
	refs := tableRefs{}
	create, update := table.Allowing(schema.OpCreate), table.Allowing(schema.OpUpdate)
	if table.Allowing(schema.OpRead) || create || update {
		refs.record = d.define("record", name, recordSchema(fields))
		refs.read = refs.record
	}
	if table.Allowing(schema.OpRead) && holdsGeometry(fields) {
		refs.read = d.define("read", name, readSchema(fields))
	}
	if create {
		refs.create = d.define("create", name, createSchema(fields))
	}
	if update {
		refs.update = d.define("update", name, updateSchema(fields))
	}
	if visitor, open := rules.Read(s, name, rules.Who{}); open && table.Allowing(schema.OpRead) {
		full := refs.read
		seen := d.define("visitor", name, readSchema(visitor.Fields()))
		refs.read = object{"anyOf": []object{full, seen}}
	}
	path := d.base + "/table/" + url.PathEscape(name)
	writers := writeAccess(table)
	located := answersGeometry(s, fields)
	d.path(table, path, map[string]operationOf{
		"get":  {schema.OpRead, func() operation { return listOperation(name, fields, located, refs) }},
		"post": {schema.OpCreate, func() operation { return createOperation(name, writers, refs) }},
	})
	d.path(table, path+"/export", map[string]operationOf{
		"get": {schema.OpRead, func() operation { return exportOperation(name, fields) }},
	})
	d.path(table, path+"/{id}", map[string]operationOf{
		"get":    {schema.OpRead, func() operation { return findOperation(name, fields, located, refs) }},
		"patch":  {schema.OpUpdate, func() operation { return updateOperation(name, writers, refs) }},
		"delete": {schema.OpDelete, func() operation { return deleteOperation(name, writers) }},
	})
}

// operationOf is an operation of a path and what a version allows it as.
type operationOf struct {
	allows   string
	describe func() operation
}

func (d *document) path(table *schema.Table, path string, operations map[string]operationOf) {
	described := object{}
	for method, one := range operations {
		if table.Allowing(one.allows) {
			described[method] = one.describe().object()
		}
	}
	if len(described) > 0 {
		d.paths[path] = described
	}
}

// writable reports a table of which some write is allowed.
func writable(table *schema.Table) bool {
	return table.Allowing(schema.OpCreate) || table.Allowing(schema.OpUpdate) || table.Allowing(schema.OpDelete)
}

// writeAccess is rules where a role writes the table, admin where the administrator alone does.
func writeAccess(table *schema.Table) string {
	for _, right := range table.Roles {
		if table.API && right == schema.RightWrite {
			return accessRules
		}
	}
	return accessAdmin
}

func listOperation(table string, fields []*schema.Field, located bool, refs tableRefs) operation {
	return operation{
		id: component("list", table), access: accessRules, parameters: listParameters(fields, located),
		success:  jsonResponse("200", "One page", pageSchema(refs.read)),
		failures: []int{400, 401, 403, 404, 405, 500, 503},
	}
}

func findOperation(table string, fields []*schema.Field, located bool, refs tableRefs) operation {
	parameters := append([]object{pathParameter(schema.ColumnID)}, readParameters(fields, located)...)
	return operation{
		id: component("get", table), access: accessRules, parameters: parameters,
		success:  jsonResponse("200", "The record", itemSchema(refs.read, true)),
		failures: []int{400, 401, 403, 404, 405, 500, 503},
	}
}

func createOperation(table, access string, refs tableRefs) operation {
	return operation{
		id: component("create", table), access: access, body: refs.create,
		success:  jsonResponse("201", "The record created", itemSchema(refs.record, false)),
		failures: []int{400, 401, 403, 404, 405, 413, 422, 500, 503},
	}
}

func updateOperation(table, access string, refs tableRefs) operation {
	return operation{
		id: component("update", table), access: access, body: refs.update,
		parameters: []object{pathParameter(schema.ColumnID)},
		success:    jsonResponse("200", "The record changed", itemSchema(refs.record, false)),
		failures:   []int{400, 401, 403, 404, 405, 409, 413, 422, 500, 503},
	}
}

func deleteOperation(table, access string) operation {
	version := queryParameter("_version", object{"type": "integer", "minimum": 1})
	version["required"] = true
	return operation{
		id: component("delete", table), access: access,
		parameters: []object{pathParameter(schema.ColumnID), version},
		success:    object{"204": object{"description": "Deleted"}},
		failures:   []int{400, 401, 403, 404, 405, 409, 422, 500, 503},
	}
}
