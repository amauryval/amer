package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type fakeSchema struct {
	err       error
	described store.Description
	planned   *store.SchemaChange
	changed   *store.SchemaChange
	table     string
	public    *schema.PublicDefinition
	calls     int
	functions map[string]schema.FunctionAccess
}

func (f *fakeSchema) Current() (*schema.Schema, int) {
	return &schema.Schema{Tables: map[string]*schema.Table{"items": {Name: "items", API: true}}, Functions: f.functions}, 7
}

func (f *fakeSchema) Describe(context.Context) (store.Description, error) {
	f.calls++
	return f.described, f.err
}

func (f *fakeSchema) Plan(_ context.Context, change store.SchemaChange) (store.SchemaPlan, error) {
	f.calls++
	f.planned = &change
	return store.SchemaPlan{Changes: true, Lost: map[string]int{"n": 2}, Problems: []schema.Problem{}}, f.err
}

func (f *fakeSchema) Change(_ context.Context, change store.SchemaChange) (int, error) {
	f.calls++
	f.changed = &change
	return change.Version + 1, f.err
}

func (f *fakeSchema) Preview(_ context.Context, table string, public *schema.PublicDefinition) (store.Page, error) {
	f.calls++
	f.table, f.public = table, public
	return store.Page{Items: []store.Record{}}, f.err
}

func Test_server_describeSchema(t *testing.T) {
	fake := &fakeSchema{described: store.Description{Version: 3, Functions: map[string]schema.FunctionAccess{
		"gone": {Users: true}, "open": {Public: true, Roles: []string{"editor"}}},
		Tables: map[string]store.TableDescription{"items": {Records: 2, Component: "geo",
			Definition: schema.Definition{Fields: []schema.FieldDefinition{}, Indexes: []schema.IndexDefinition{}, Roles: map[string]schema.Right{}}}}}}
	handler, _ := setupAPI(t, Config{Schema: fake, Functions: map[string]Function{
		"open":   {Serve: answerNothing},
		"closed": {Serve: answerNothing},
		"at":     {Serve: answerNothing, Address: gen.Address{Method: http.MethodGet, Path: "/orders/{id}"}},
	}})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/api/schema", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"version":3,
		"tables":{"items":{"fields":[],"indexes":[],"api":false,"public":null,"records":2,"component":"geo","realtime":false,"roles":{}}},
		"functions":{"open":{"public":true,"users":false,"roles":["editor"],"method":"POST","path":"/api/rpc/open"},"closed":{"public":false,"users":false,"roles":[],"method":"POST","path":"/api/rpc/closed"},"at":{"public":false,"users":false,"roles":[],"method":"GET","path":"/orders/{id}"},"gone":{"public":false,"users":true,"roles":[],"missing":true}}}`, rec.Body.String())
}

func Test_server_changeSchema(t *testing.T) {
	const (
		table    = "/api/schema/tables/items"
		function = "/api/schema/functions/"
		notBody  = `{"path":"","code":"type","params":{"type":"object"}}`
	)
	title := schema.Definition{Fields: []schema.FieldDefinition{{Name: "n", Type: schema.Integer, Default: json.Number("9007199254740993")}}, API: true}
	put, del := http.MethodPut, http.MethodDelete
	cases := []struct {
		name         string
		method       string
		target       string
		body         string
		want         *schema.Change
		wantProblems string
		wantStatus   int
	}{
		{name: "put a table", method: put, target: table, body: `{"version":3,"api":true,"fields":[{"name":"n","type":"integer","default":9007199254740993}]}`,
			want: &schema.Change{Table: "items", Put: &title}},
		{name: "put a table with roles and realtime", method: put, target: table, body: `{"version":3,"fields":[{"name":"n","type":"integer"}],"roles":{"editor":"write"},"realtime":true}`,
			want: &schema.Change{Table: "items", Put: &schema.Definition{Fields: []schema.FieldDefinition{{Name: "n", Type: schema.Integer}},
				Roles: map[string]schema.Right{"editor": schema.RightWrite}, Realtime: true}}},
		{name: "drop a table", method: del, target: table + "?version=3", want: &schema.Change{Table: "items", Drop: true}},
		{name: "open a function", method: put, target: function + "f", body: `{"version":3,"public":true}`, want: &schema.Change{Function: "f", Access: schema.FunctionAccess{Public: true}}},
		{name: "open a function to the users", method: put, target: function + "f", body: `{"version":3,"public":false,"users":true}`, want: &schema.Change{Function: "f", Access: schema.FunctionAccess{Users: true}}},
		{name: "open a function to roles", method: put, target: function + "f", body: `{"version":3,"public":false,"roles":["a"]}`, want: &schema.Change{Function: "f", Access: schema.FunctionAccess{Roles: []string{"a"}}}},
		{name: "close a function the binary lacks", method: put, target: function + "gone", body: `{"version":3,"public":false}`, want: &schema.Change{Function: "gone"}},
		{name: "open a function the binary lacks", method: put, target: function + "gone", body: `{"version":3,"public":true}`, wantStatus: http.StatusNotFound},
		{name: "close a function nobody knows", method: put, target: function + "nope", body: `{"version":3,"public":false}`, wantStatus: http.StatusNotFound},
		{name: "a table without a version", method: put, target: table, body: `{"fields":[]}`, wantProblems: `{"path":"version","code":"required"}`},
		{name: "a version below 0", method: put, target: table, body: `{"version":-1,"fields":[]}`, wantProblems: `{"path":"version","code":"min","params":{"min":0}}`},
		{name: "an unknown key", method: put, target: table, body: `{"version":3,"fields":[],"x":1}`, wantProblems: notBody},
		{name: "a wrong shape", method: put, target: table, body: `{"version":3,"fields":"x"}`, wantProblems: notBody},
		{name: "not an object", method: put, target: table, body: `[]`, wantProblems: notBody},
		{name: "a dry_run that is neither", method: put, target: table + "?dry_run=1", body: `{}`, wantProblems: `{"path":"dry_run","code":"type","params":{"type":"boolean"}}`},
		{name: "a drop, every problem at once", method: del, target: table + "?version=x&dry_run=true&dry_run=true&y=1",
			wantProblems: `{"path":"y","code":"unknown"},{"path":"version","code":"type","params":{"type":"integer"}},{"path":"dry_run","code":"duplicate"}`},
		{name: "a function, every problem at once", method: put, target: function + "f", body: `{"x":1,"public":null}`,
			wantProblems: `{"path":"x","code":"unknown"},{"path":"version","code":"required"},{"path":"public","code":"type","params":{"type":"boolean"}}`},
		{name: "a function without public", method: put, target: function + "f", body: `{"version":0}`, wantProblems: `{"path":"public","code":"required"}`},
		{name: "a function, its access wrong in every key", method: put, target: function + "f", body: `{"version":1,"users":"x","roles":[1],"a":2}`,
			wantProblems: `{"path":"a","code":"unknown"},{"path":"public","code":"required"},{"path":"users","code":"type","params":{"type":"boolean"}},{"path":"roles.0","code":"type","params":{"type":"text"}}`},
		{name: "a function whose roles are not a list", method: put, target: function + "f", body: `{"version":3,"public":false,"roles":"a"}`,
			wantProblems: `{"path":"roles","code":"type","params":{"type":"array"}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSchema{functions: map[string]schema.FunctionAccess{"gone": {Public: true}}}
			handler, _ := setupAPI(t, Config{Schema: fake, Functions: map[string]Function{"f": {Serve: answerNothing}}})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			if c.want == nil {
				assert.Zero(t, fake.calls)
				if c.wantProblems != "" {
					assert.Equal(t, http.StatusBadRequest, rec.Code)
					assert.JSONEq(t, problemsBody(c.wantProblems), rec.Body.String())
					return
				}
				assert.Equal(t, c.wantStatus, rec.Code)
				return
			}
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, `{"version":4}`, rec.Body.String())
			assert.Equal(t, &store.SchemaChange{Version: 3, Change: *c.want}, fake.changed)

			separator := "?"
			if c.method == del {
				separator = "&"
			}
			fake.changed = nil
			dry := serve(handler, setupRequest(t, c.method, c.target+separator+"dry_run=true", c.body, nil))
			assert.Equal(t, http.StatusOK, dry.Code)
			assert.JSONEq(t, `{"changes":true,"lost":{"n":2},"problems":[]}`, dry.Body.String())
			assert.Equal(t, &store.SchemaChange{Version: 3, Change: *c.want}, fake.planned)
			assert.Nil(t, fake.changed)
		})
	}
}

func Test_server_changeSchema_failure(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "another version in place", err: &store.SchemaConflictError{Current: 5}, wantBody: `{"code":"conflict","params":{"version":5}}`},
		{name: "not supported", err: &schema.UnsupportedError{Table: "items", Field: "n"}, wantBody: `{"code":"unsupported","params":{"table":"items","field":"n"}}`},
		{name: "named by a hook", err: &store.InUseError{Table: "items"}, wantBody: `{"code":"in_use","params":{"table":"items"}}`},
		{name: "the table of a component", err: &schema.ComponentTableError{Table: "items"}, wantBody: `{"code":"component_table","params":{"table":"items"}}`},
		{name: "a table pointed at", err: &store.ReferencedError{Table: "b", Field: "a"}, wantBody: `{"code":"referenced","params":{"table":"b","field":"a"}}`},
		{name: "an unknown table", err: store.ErrNoTable, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Schema: &fakeSchema{err: c.err}})
			if c.wantStatus == 0 {
				c.wantStatus = http.StatusConflict
			}

			rec := serve(handler, setupRequest(t, http.MethodDelete, "/api/schema/tables/items?version=1", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_openAPI(t *testing.T) {
	handler, _ := setupAPI(t, Config{Schema: &fakeSchema{}})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/api/openapi.json", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	var document struct {
		OpenAPI string                    `json:"openapi"`
		Info    struct{ Version string }  `json:"info"`
		Paths   map[string]map[string]any `json:"paths"`
	}
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &document))
	assert.Equal(t, "3.1.0", document.OpenAPI)
	assert.Equal(t, "7", document.Info.Version)
	assert.Contains(t, document.Paths, "/api/table/items")
}

func Test_server_previewVisitor(t *testing.T) {
	cases := []struct {
		name         string
		query        string
		body         string
		wantProblems string
	}{
		{name: "the rules given", body: `{"public":{"fields":["title"],"where":{"n":1}}}`},
		{name: "no rules", body: `{}`, wantProblems: `{"path":"public","code":"required"}`},
		{name: "null rules", body: `{"public":null}`, wantProblems: `{"path":"public","code":"required"}`},
		{name: "another key", body: `{"public":{"fields":[]},"fields":[]}`, wantProblems: `{"path":"","code":"type","params":{"type":"object"}}`},
		{name: "a parameter", query: "?limit=1", body: `{"public":{"fields":[]}}`, wantProblems: `{"path":"limit","code":"unknown"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSchema{}
			handler, _ := setupAPI(t, Config{Schema: fake})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/schema/tables/items/visitor"+c.query, c.body, nil))

			if c.wantProblems != "" {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				assert.JSONEq(t, problemsBody(c.wantProblems), rec.Body.String())
				assert.Zero(t, fake.calls)
				return
			}
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, `{"items":[],"next":null}`, rec.Body.String())
			assert.Equal(t, "items", fake.table)
			assert.Equal(t, &schema.PublicDefinition{Fields: []string{"title"}, Where: map[string]any{"n": json.Number("1")}}, fake.public)
		})
	}
}

func Test_server_schema_access(t *testing.T) {
	routes := append((&server{}).schemaRoutes(), Route{Method: http.MethodGet, Pattern: "/api/openapi.json"})
	for _, route := range routes {
		for _, c := range []struct {
			caller auth.Caller
			want   int
		}{
			{callerVisitor, http.StatusUnauthorized},
			{callerStranger, http.StatusForbidden},
			{callerUnavailable, http.StatusServiceUnavailable},
		} {
			t.Run(route.Method+" "+route.Pattern+" "+http.StatusText(c.want), func(t *testing.T) {
				fake := &fakeSchema{}
				handler, _ := setupAPI(t, Config{Schema: fake, SignIn: &fakeSignIn{caller: c.caller}})

				rec := serve(handler, setupRequest(t, route.Method, route.Pattern, `{}`, nil))

				assert.Equal(t, c.want, rec.Code)
				assert.Zero(t, fake.calls)
			})
		}
	}
}
