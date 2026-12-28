package gen_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const golden = "testdata/client.gen.ts"

var update = flag.Bool("update", false, "write the client the front's tests read")

var sampleServed = map[string]gen.Address{"contact": {Method: http.MethodPost, Path: "/api/rpc/contact"}}

func setupSample(t *testing.T) *schema.Schema {
	t.Helper()
	s, err := store.Open(t.Context(), store.Options{Dir: t.TempDir(), Logger: slog.New(slog.DiscardHandler)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	content, err := os.ReadFile("testdata/schema.json")
	require.NoError(t, err)
	var tables []struct {
		Table      string
		Definition json.RawMessage
	}
	require.NoError(t, json.Unmarshal(content, &tables))
	changes := []schema.Change{{Function: "contact", Access: schema.FunctionAccess{Public: true}}}
	for _, table := range tables {
		definition, err := schema.DecodeDefinition(table.Definition)
		require.NoError(t, err)
		changes = append(changes, schema.Change{Table: table.Table, Put: definition})
	}
	for version, change := range changes {
		_, err := s.Change(t.Context(), store.SchemaChange{Change: change, Version: version})
		require.NoError(t, err)
	}
	current, _ := s.Current()
	return current
}

func setupDocument(t *testing.T, s *schema.Schema, served map[string]gen.Address) map[string]any {
	t.Helper()
	content, err := gen.OpenAPI(s, 3, served)
	require.NoError(t, err)
	again, err := gen.OpenAPI(s, 3, served)
	require.NoError(t, err)
	require.Equal(t, string(content), string(again))
	var document map[string]any
	require.NoError(t, json.Unmarshal(content, &document))
	return document
}

func dig(t *testing.T, value any, path ...string) any {
	t.Helper()
	for _, name := range path {
		object, ok := value.(map[string]any)
		require.True(t, ok, "%s is in no object", name)
		require.Contains(t, object, name)
		value = object[name]
	}
	return value
}

func Test_TypeScript(t *testing.T) {
	written := gen.TypeScript(setupSample(t), nil)
	if *update {
		require.NoError(t, os.WriteFile(golden, written, 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)

	assert.Equal(t, string(want), string(written), "run go test ./internal/gen -update")
}

func Test_TypeScript_names(t *testing.T) {
	name := `it's "a\b"` + "\n*/"
	s := &schema.Schema{
		Tables: map[string]*schema.Table{name: {Name: name, API: true,
			Fields: []*schema.Field{{Name: "a-b", Type: schema.Text, Values: []any{"it's"}, Required: true}},
			Public: &schema.Public{Fields: []string{"a-b"}}}},
		Functions: map[string]schema.FunctionAccess{"b": {Public: true}, "a": {Public: true}},
	}

	written := string(gen.TypeScript(s, nil))

	assert.Contains(t, written, `    'it\'s "a\\b"\n*/': {`)
	assert.Contains(t, written, `'a-b': 'it\'s'`+"\n")
	assert.Contains(t, written, "export type PublicFunction = 'a' | 'b'\n")
}

func Test_TypeScript_functionsNotPublic(t *testing.T) {
	s := &schema.Schema{Functions: map[string]schema.FunctionAccess{
		"open":  {Public: true},
		"users": {Users: true},
		"roles": {Roles: []string{"editor"}},
	}}

	written := string(gen.TypeScript(s, nil))

	assert.Contains(t, written, "export type PublicFunction = 'open'\n")
}

func Test_TypeScript_addressed(t *testing.T) {
	s := &schema.Schema{Functions: map[string]schema.FunctionAccess{
		"files": {Public: true},
		"open":  {Public: true},
	}}

	written := string(gen.TypeScript(s, []string{"files"}))

	assert.Contains(t, written, "export type PublicFunction = 'open'\n")
	assert.NotContains(t, written, "'files'")
}

func Test_TypeScript_empty(t *testing.T) {
	written := gen.TypeScript(&schema.Schema{Tables: map[string]*schema.Table{"items": {Name: "items", API: true}}}, nil)

	for _, want := range []string{"export interface Tables {}\n", "export interface Filters {}\n", "export type PublicFunction = never\n"} {
		assert.True(t, bytes.Contains(written, []byte(want)), want)
	}
}

func Test_OpenAPI_paths(t *testing.T) {
	s := setupSample(t)
	s.Tables["tags"].API = false
	document := setupDocument(t, s, sampleServed)

	got := accessOf(t, document)

	assert.Equal(t, map[string]string{
		"get /api/t/notes": "rules", "post /api/t/notes": "admin",
		"get /api/t/notes/{id}": "rules", "patch /api/t/notes/{id}": "admin", "delete /api/t/notes/{id}": "admin",
		"get /api/t/private": "rules", "post /api/t/private": "admin",
		"get /api/t/private/{id}": "rules", "patch /api/t/private/{id}": "admin", "delete /api/t/private/{id}": "admin",
		"post /api/batch": "admin", "post /api/rpc/contact": "public",
	}, got)
	assert.Equal(t, "3", dig(t, document, "info", "version"))
}

func Test_OpenAPI_functionsNotPublic(t *testing.T) {
	s := setupSample(t)
	s.Functions["users"] = schema.FunctionAccess{Users: true}
	s.Functions["roles"] = schema.FunctionAccess{Roles: []string{"editor"}}

	got := accessOf(t, setupDocument(t, s, sampleServed))

	assert.Contains(t, got, "post /api/rpc/contact")
	assert.NotContains(t, got, "post /api/rpc/users")
	assert.NotContains(t, got, "post /api/rpc/roles")
}

func Test_OpenAPI_addresses(t *testing.T) {
	s := setupSample(t)
	for _, name := range []string{"files", "index", "order", "save", "remove", "hidden"} {
		s.Functions[name] = schema.FunctionAccess{Public: true}
	}
	served := map[string]gen.Address{
		"files":  {Method: http.MethodGet, Path: "/files/{path...}"},
		"index":  {Method: http.MethodGet, Path: "/a/{$}"},
		"order":  {Method: http.MethodGet, Path: "/orders/{id}"},
		"save":   {Method: http.MethodPost, Path: "/orders/{id}"},
		"remove": {Method: http.MethodDelete, Path: "/orders/{id}"},
	}
	document := setupDocument(t, s, served)

	got := accessOf(t, document)

	assert.Equal(t, "public", got["get /files/{path}"])
	assert.Equal(t, "public", got["get /a/"])
	assert.Equal(t, "public", got["get /orders/{id}"])
	assert.Equal(t, "public", got["post /orders/{id}"])
	assert.Equal(t, "public", got["delete /orders/{id}"])
	assert.NotContains(t, got, "post /api/rpc/hidden")
	assert.NotContains(t, got, "post /api/rpc/contact")
	assert.Equal(t, []any{map[string]any{"name": "path", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}},
		dig(t, document, "paths", "/files/{path}", "get", "parameters"))
	assert.NotContains(t, dig(t, document, "paths", "/orders/{id}", "get"), "requestBody")
	assert.NotContains(t, dig(t, document, "paths", "/orders/{id}", "delete"), "requestBody")
	assert.Contains(t, dig(t, document, "paths", "/orders/{id}", "post"), "requestBody")
	assert.Len(t, dig(t, document, "paths", "/orders/{id}"), 3)
}

func Test_OpenAPI_samePath(t *testing.T) {
	s := setupSample(t)
	s.Functions["a"] = schema.FunctionAccess{Public: true}
	s.Functions["b"] = schema.FunctionAccess{Public: true}
	served := map[string]gen.Address{
		"a": {Method: http.MethodGet, Path: "/a/{id}"},
		"b": {Method: http.MethodGet, Path: "/a/{id...}"},
	}
	document := setupDocument(t, s, served)

	assert.Equal(t, "call.a", dig(t, document, "paths", "/a/{id}", "get", "operationId"))
}

func accessOf(t *testing.T, document map[string]any) map[string]string {
	t.Helper()
	got := map[string]string{}
	for path, operations := range dig(t, document, "paths").(map[string]any) {
		for method, operation := range operations.(map[string]any) {
			got[method+" "+path] = dig(t, operation, "x-access").(string)
		}
	}
	return got
}

func Test_OpenAPI_paths_roles(t *testing.T) {
	s := setupSample(t)
	s.Tables["tags"].API = false
	s.Tables["notes"].Roles = map[string]schema.Right{"editor": schema.RightWrite}
	document := setupDocument(t, s, sampleServed)

	got := accessOf(t, document)

	assert.Equal(t, map[string]string{
		"get /api/t/notes": "rules", "post /api/t/notes": "rules",
		"get /api/t/notes/{id}": "rules", "patch /api/t/notes/{id}": "rules", "delete /api/t/notes/{id}": "rules",
		"get /api/t/private": "rules", "post /api/t/private": "admin",
		"get /api/t/private/{id}": "rules", "patch /api/t/private/{id}": "admin", "delete /api/t/private/{id}": "admin",
		"post /api/batch": "rules", "post /api/rpc/contact": "public",
	}, got)
}

func Test_TypeScript_roles(t *testing.T) {
	s := setupSample(t)
	s.Tables["notes"].Roles = map[string]schema.Right{"editor": schema.RightWrite}
	s.Tables["notes"].Realtime = true
	want, err := os.ReadFile(golden)
	require.NoError(t, err)

	assert.Equal(t, string(want), string(gen.TypeScript(s, nil)))
}

func Test_OpenAPI_schemas(t *testing.T) {
	document := setupDocument(t, setupSample(t), sampleServed)
	cases := []struct {
		component string
		field     string
		want      string
	}{
		{component: "record.notes", field: "title", want: `{"type":"string","minLength":1,"maxLength":80,"pattern":"^(?:[a-z ]+)$"}`},
		{component: "record.notes", field: "status", want: `{"type":["string","null"],"enum":["draft","published",null]}`},
		{component: "record.notes", field: "n", want: `{"type":["integer","null"],"minimum":0,"maximum":10,"enum":[1,2,3,null]}`},
		{component: "record.notes", field: "done", want: `{"type":["boolean","null"]}`},
		{component: "record.notes", field: "day", want: `{"type":["string","null"],"format":"date"}`},
		{component: "record.notes", field: "at", want: `{"type":["string","null"],"format":"date-time"}`},
		{component: "record.notes", field: "data", want: `{}`},
		{component: "record.notes", field: "tags", want: `{"type":"array","items":{"type":"string"},"uniqueItems":true}`},
		{component: "record.notes", field: "_version", want: `{"type":"integer","readOnly":true}`},
		{component: "record.notes", field: "secret", want: `{"type":["string","null"]}`},
		{component: "record.notes", field: "raw"},
		{component: "visitor.notes", field: "score", want: `{"type":["number","null"]}`},
		{component: "visitor.notes", field: "secret"},
		{component: "create.notes", field: "id", want: `{"type":"string"}`},
		{component: "create.notes", field: "created_at"},
		{component: "update.notes", field: "_version", want: `{"type":"integer","minimum":1}`},
		{component: "update.notes", field: "id"},
	}
	for _, c := range cases {
		t.Run(c.component+" "+c.field, func(t *testing.T) {
			properties := dig(t, document, "components", "schemas", c.component, "properties").(map[string]any)
			if c.want == "" {
				assert.NotContains(t, properties, c.field)
				return
			}
			got, err := json.Marshal(dig(t, properties, c.field))
			require.NoError(t, err)
			assert.JSONEq(t, c.want, string(got))
		})
	}
	schemas := dig(t, document, "components", "schemas")
	assert.Equal(t, []any{"title"}, dig(t, schemas, "create.notes", "required"))
	assert.Equal(t, []any{"_version"}, dig(t, schemas, "update.notes", "required"))
	assert.Equal(t, false, dig(t, schemas, "create.notes", "additionalProperties"))
	assert.NotContains(t, schemas, "visitor.private")
}

func Test_OpenAPI_parameters(t *testing.T) {
	s := setupSample(t)
	document := setupDocument(t, s, sampleServed)
	view, ok := rules.Read(s, "notes", rules.Who{Administrator: true})
	require.True(t, ok)
	samples := map[string]string{"_version": "1", "n": "1", "score": "1.5", "done": "true", "day": "2026-01-01", "at": "2026-01-01"}
	var filters []string
	for _, parameter := range dig(t, document, "paths", "/api/t/notes", "get", "parameters").([]any) {
		name := dig(t, parameter, "name").(string)
		field, isFilter := strings.CutPrefix(name, "filter[")
		if !isFilter {
			continue
		}
		filters = append(filters, name)
		field, _, _ = strings.Cut(field, "]")
		value, typed := samples[field]
		if strings.HasSuffix(name, "[null]") {
			value = "true"
		} else if !typed {
			value = "2026-01-01"
		}
		_, problems := view.List(url.Values{name: {value}})
		assert.Empty(t, problems, name)
	}

	for _, want := range []string{"filter[n]", "filter[n][gte]", "filter[n][in]", "filter[tags][has]", "filter[data][null]", "filter[secret]"} {
		assert.Contains(t, filters, want)
	}
	for _, refused := range []string{"filter[done][gt]", "filter[data]", "filter[tags]", "filter[raw]"} {
		assert.False(t, slices.Contains(filters, refused), refused)
	}
}

func Test_OpenAPI_references(t *testing.T) {
	odd := func(name string) *schema.Table { return &schema.Table{Name: name, API: true} }
	s := &schema.Schema{Tables: map[string]*schema.Table{"a b": odd("a b"), "a.20b": odd("a.20b"), "é/{x}": odd("é/{x}")},
		Functions: map[string]schema.FunctionAccess{"f/g": {Public: true}}}
	document := setupDocument(t, s, map[string]gen.Address{"f/g": {Method: http.MethodPost, Path: "/api/rpc/f%2Fg"}})
	var follow func(value any)
	follow = func(value any) {
		switch v := value.(type) {
		case []any:
			for _, element := range v {
				follow(element)
			}
		case map[string]any:
			if reference, ok := v["$ref"].(string); ok {
				dig(t, document, strings.Split(strings.TrimPrefix(reference, "#/"), "/")...)
			}
			for _, member := range v {
				follow(member)
			}
		}
	}

	follow(document)

	assert.Len(t, dig(t, document, "components", "schemas"), 1+3*len(s.Tables))
	assert.Contains(t, dig(t, document, "paths"), "/api/rpc/f%2Fg")
	assert.Contains(t, dig(t, document, "paths"), "/api/t/a%20b")
}
