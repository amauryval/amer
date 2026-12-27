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

func (d *document) table(s *schema.Schema, name string) {
	admin, _ := rules.Read(s, name, true)
	fields := admin.Fields()
	refs := tableRefs{
		record: d.define("record", name, recordSchema(fields)),
		create: d.define("create", name, createSchema(fields)),
		update: d.define("update", name, updateSchema(fields)),
	}
	refs.read = refs.record
	if visitor, open := rules.Read(s, name, false); open {
		seen := d.define("visitor", name, recordSchema(visitor.Fields()))
		refs.read = object{"anyOf": []object{refs.record, seen}}
	}
	path := "/api/t/" + url.PathEscape(name)
	d.paths[path] = object{
		"get":  listOperation(name, fields, refs).object(),
		"post": createOperation(name, refs).object(),
	}
	d.paths[path+"/{id}"] = object{
		"get":    findOperation(name, fields, refs).object(),
		"patch":  updateOperation(name, refs).object(),
		"delete": deleteOperation(name).object(),
	}
}

func listOperation(table string, fields []*schema.Field, refs tableRefs) operation {
	return operation{
		id: component("list", table), access: accessRules, parameters: listParameters(fields),
		success:  jsonResponse("200", "One page", pageSchema(refs.read)),
		failures: []int{400, 401, 403, 404, 405, 500, 503},
	}
}

func findOperation(table string, fields []*schema.Field, refs tableRefs) operation {
	parameters := append([]object{idParameter()}, readParameters(fields)...)
	return operation{
		id: component("get", table), access: accessRules, parameters: parameters,
		success:  jsonResponse("200", "The record", itemSchema(refs.read, true)),
		failures: []int{400, 401, 403, 404, 405, 500, 503},
	}
}

func createOperation(table string, refs tableRefs) operation {
	return operation{
		id: component("create", table), access: accessAdmin, body: refs.create,
		success:  jsonResponse("201", "The record created", itemSchema(refs.record, false)),
		failures: []int{400, 401, 403, 404, 405, 413, 422, 500, 503},
	}
}

func updateOperation(table string, refs tableRefs) operation {
	return operation{
		id: component("update", table), access: accessAdmin, body: refs.update,
		parameters: []object{idParameter()},
		success:    jsonResponse("200", "The record changed", itemSchema(refs.record, false)),
		failures:   []int{400, 401, 403, 404, 405, 409, 413, 422, 500, 503},
	}
}

func deleteOperation(table string) operation {
	version := queryParameter("_version", object{"type": "integer", "minimum": 1})
	version["required"] = true
	return operation{
		id: component("delete", table), access: accessAdmin,
		parameters: []object{idParameter(), version},
		success:    object{"204": object{"description": "Deleted"}},
		failures:   []int{400, 401, 403, 404, 405, 409, 422, 500, 503},
	}
}
