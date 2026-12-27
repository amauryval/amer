package gen

import (
	"encoding/json"
	"fmt"
	"net/url"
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
	paths   object
	schemas object
}

// OpenAPI describes in OpenAPI 3.1 the tables switched on, the batch and the public functions of a
// schema, at that version.
func OpenAPI(s *schema.Schema, version int) ([]byte, error) {
	d := document{paths: object{}, schemas: object{problemName: problemSchema()}}
	for _, name := range tableNames(s) {
		if s.Tables[name].API {
			d.table(s, name)
		}
	}
	d.batch(s)
	for _, name := range functionNames(s) {
		d.function(name)
	}
	return json.Marshal(object{
		"openapi":    "3.1.0",
		"info":       object{"title": "Amer tables", "version": strconv.Itoa(version)},
		"paths":      d.paths,
		"components": object{"schemas": d.schemas, "responses": failureResponses()},
	})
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
	d.paths["/api/batch"] = object{"post": operation{
		id: "batch", access: access, body: batchSchema(),
		success:  jsonResponse("200", "One record per write, null for a delete", batchAnswerSchema()),
		failures: []int{400, 401, 403, 404, 405, 409, 413, 422, 500, 503},
	}.object()}
}

func (d *document) function(name string) {
	d.paths["/api/rpc/"+url.PathEscape(name)] = object{"post": operation{
		id: component("call", name), access: accessPublic, body: object{}, optionalBody: true,
		success:  object{"200": object{"description": "What the function answers, streamed if need be"}},
		failures: []int{400, 403, 404, 405, 409, 413, 422, 500, 503},
	}.object()}
}
