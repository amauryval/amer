package gen

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// Who may call an operation, as x-access says it.
const (
	accessAdmin  = "admin"
	accessRules  = "rules"
	accessPublic = "public"
)

type document struct {
	// base is the path the records are served under.
	base    string
	paths   object
	schemas object
}

// OpenAPI describes in OpenAPI 3.1 the tables switched on, the batch and the public functions of a
// schema, at that version, the records under the prefix, each function where served says it is; one
// not served is left out.
func OpenAPI(s *schema.Schema, prefix string, version int, served map[string]Address) ([]byte, error) {
	return openAPI(prefix+apiBase, s, version, served)
}

func openAPI(base string, s *schema.Schema, version int, served map[string]Address) ([]byte, error) {
	d := document{base: base, paths: object{}, schemas: object{problemName: problemSchema()}}
	listed := slices.DeleteFunc(tableNames(s), func(name string) bool { return !s.Tables[name].API })
	for _, name := range listed {
		d.table(s, name)
	}
	if len(listed) == 0 || slices.ContainsFunc(listed, func(name string) bool { return writable(s.Tables[name]) }) {
		d.batch(s)
	}
	for _, name := range functionNames(s) {
		if at, ok := served[name]; ok {
			d.function(name, at)
		}
	}
	if s.Deprecated {
		d.deprecate()
	}
	return json.Marshal(object{
		"openapi":    "3.1.0",
		"info":       object{"title": "Amer tables", "version": strconv.Itoa(version)},
		"paths":      d.paths,
		"components": object{"schemas": d.schemas, "responses": failureResponses()},
	})
}

// deprecate marks the operations of the version; the functions have none.
func (d *document) deprecate() {
	for address, path := range d.paths {
		if !strings.HasPrefix(address, d.base+"/") {
			continue
		}
		for _, operation := range path.(object) {
			operation.(object)["deprecated"] = true
		}
	}
}

// component names a component: the kind, then the name with every byte a component cannot hold
// written ".xx", so that two names never give one component.
func component(kind, name string) string {
	var safe strings.Builder
	safe.WriteString(kind + ".")
	for _, b := range []byte(name) {
		switch {
		case b == '_' || b == '-' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z':
			safe.WriteByte(b)
		default:
			fmt.Fprintf(&safe, ".%02X", b)
		}
	}
	return safe.String()
}

func ref(section, name string) object {
	return object{"$ref": "#/components/" + section + "/" + name}
}

// define adds a schema of a table and returns the reference to it.
func (d *document) define(kind, table string, definition object) object {
	name := component(kind, table)
	d.schemas[name] = definition
	return ref("schemas", name)
}

func (d *document) batch(s *schema.Schema) {
	access := accessAdmin
	for _, table := range s.Tables {
		if writeAccess(table) == accessRules {
			access = accessRules
		}
	}
	d.paths[d.base+"/batch"] = object{"post": operation{
		id: "batch", access: access, body: batchSchema(),
		success:  jsonResponse("200", "One record per write, null for a delete", batchAnswerSchema()),
		failures: []int{400, 401, 403, 404, 405, 409, 413, 422, 500, 503},
	}.object()}
}
