package gen

import (
	"net/http"
	"strings"
)

// Address is the method and the path, as a pattern of net/http, a function is served at.
type Address struct {
	Method string `json:"method,omitempty"`
	Path   string `json:"path,omitempty"`
}

func (d *document) function(name string, at Address) {
	path, parameters := templated(at.Path)
	var body object
	if at.Method != http.MethodGet && at.Method != http.MethodDelete {
		body = object{}
	}
	item, ok := d.paths[path].(object)
	if !ok {
		item = object{}
		d.paths[path] = item
	}
	method := strings.ToLower(at.Method)
	// Two addresses net/http tells apart may be one for OpenAPI: the first by name is described.
	if item[method] != nil {
		return
	}
	item[method] = operation{
		id: component("call", name), access: accessPublic, parameters: parameters, body: body, optionalBody: true,
		success:  object{"200": object{"description": "What the function answers, streamed if need be"}},
		failures: []int{400, 403, 404, 405, 409, 413, 422, 500, 503},
	}.object()
}

// templated writes a path of net/http as one of OpenAPI, with the parameters it holds.
func templated(path string) (string, []object) {
	var parameters []object
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		inner, ok := strings.CutPrefix(segment, "{")
		if !ok {
			continue
		}
		name := strings.TrimSuffix(strings.TrimSuffix(inner, "}"), "...")
		if name == "$" {
			segments[i] = ""
			continue
		}
		segments[i] = "{" + name + "}"
		parameters = append(parameters, pathParameter(name))
	}
	return strings.Join(segments, "/"), parameters
}
