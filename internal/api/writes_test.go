package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type fakeWrites struct {
	err    error
	who    rules.Who
	writes []store.Write
}

func (f *fakeWrites) Apply(_ context.Context, who rules.Who, writes []store.Write) ([]store.Record, error) {
	f.who, f.writes = who, writes
	if f.err != nil {
		return nil, f.err
	}
	records := make([]store.Record, len(writes))
	for i, write := range writes {
		if write.Op != store.Delete {
			records[i] = store.Record{"id": "a"}
		}
	}
	return records, nil
}

func problemsBody(problems string) string {
	return `{"code":"invalid","params":{"problems":[` + problems + `]}}`
}

func Test_server_writes(t *testing.T) {
	const notObject = `{"path":"","code":"type","params":{"type":"object"}}`
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
		wantBody   string
		want       *store.Write
	}{
		{name: "create", method: http.MethodPost, target: "/api/table/items", body: `{"id":"x","n":9007199254740993,"title":null}`,
			wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`,
			want: &store.Write{Op: store.Create, Table: "items", Values: store.Record{"id": "x", "n": json.Number("9007199254740993"), "title": nil}}},
		{name: "update", method: http.MethodPatch, target: "/api/table/items/a", body: `{"title":"b","_version":3}`,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`,
			want: &store.Write{Op: store.Update, Table: "items", ID: "a", Version: 3, Values: store.Record{"title": "b"}}},
		{name: "delete", method: http.MethodDelete, target: "/api/table/items/a?_version=3", wantStatus: http.StatusNoContent,
			want: &store.Write{Op: store.Delete, Table: "items", ID: "a", Version: 3}},
		{name: "update without a version", method: http.MethodPatch, target: "/api/table/items/a", body: `{}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"required"}`)},
		{name: "update from version 0", method: http.MethodPatch, target: "/api/table/items/a", body: `{"_version":0}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"min","params":{"min":1}}`)},
		{name: "a version that is a text", method: http.MethodPatch, target: "/api/table/items/a", body: `{"_version":"1"}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"type","params":{"type":"integer"}}`)},
		{name: "delete without a version", method: http.MethodDelete, target: "/api/table/items/a",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"required"}`)},
		{name: "delete with an empty version", method: http.MethodDelete, target: "/api/table/items/a?_version=",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"type","params":{"type":"integer"}}`)},
		{name: "delete with two versions", method: http.MethodDelete, target: "/api/table/items/a?_version=1&_version=2",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"_version","code":"duplicate"}`)},
		{name: "delete with another parameter", method: http.MethodDelete, target: "/api/table/items/a?_version=1&as=visitor",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
		{name: "create takes no parameter", method: http.MethodPost, target: "/api/table/items?as=visitor", body: `{}`,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
		{name: "a query that cannot be read whole", method: http.MethodDelete, target: "/api/table/items/a?_version=1;x",
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"query","code":"unknown"}`)},
		{name: "no body", method: http.MethodPost, target: "/api/table/items", wantStatus: http.StatusBadRequest, wantBody: problemsBody(notObject)},
		{name: "a list for body", method: http.MethodPost, target: "/api/table/items", body: `[]`, wantStatus: http.StatusBadRequest, wantBody: problemsBody(notObject)},
		{name: "two values in the body", method: http.MethodPost, target: "/api/table/items", body: `{} {}`, wantStatus: http.StatusBadRequest, wantBody: problemsBody(notObject)},
		{name: "something after the body", method: http.MethodPost, target: "/api/table/items", body: `{} x`, wantStatus: http.StatusBadRequest, wantBody: problemsBody(notObject)},
		{name: "a body over the limit", method: http.MethodPost, target: "/api/table/items", body: `{"a":"` + strings.Repeat("a", maxBodyBytes) + `"}`,
			wantStatus: http.StatusRequestEntityTooLarge, wantBody: `{"code":"too_large"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			writes := &fakeWrites{}
			handler, _ := setupAPI(t, Config{Writes: writes})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody == "" {
				assert.Empty(t, rec.Body.String())
			} else {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
			if c.want == nil {
				assert.Empty(t, writes.writes)
				return
			}
			assert.Equal(t, []store.Write{*c.want}, writes.writes)
		})
	}
}

func Test_server_batch(t *testing.T) {
	const one = `{"op":"delete","table":"items","id":"a","_version":1}`
	cases := []struct {
		name         string
		body         string
		wantProblems string
		want         []store.Write
	}{
		{name: "each operation", body: `{"writes":[{"op":"create","table":"items","id":"a","values":{"n":1}},` +
			`{"op":"update","table":"items","id":"a","_version":1,"values":{"n":null}},` + one + `]}`,
			want: []store.Write{
				{Op: store.Create, Table: "items", ID: "a", Values: store.Record{"id": "a", "n": json.Number("1")}},
				{Op: store.Update, Table: "items", ID: "a", Version: 1, Values: store.Record{"n": nil}},
				{Op: store.Delete, Table: "items", ID: "a", Version: 1},
			}},
		{name: "no writes, and another key", body: `{"x":1}`, wantProblems: `{"path":"x","code":"unknown"},{"path":"writes","code":"required"}`},
		{name: "not a list", body: `{"writes":{}}`, wantProblems: `{"path":"writes","code":"type","params":{"type":"list"}}`},
		{name: "an empty list", body: `{"writes":[]}`, wantProblems: `{"path":"writes","code":"min","params":{"min":1}}`},
		{name: "101 writes", body: `{"writes":[` + strings.Repeat(one+",", 100) + one + `]}`, wantProblems: `{"path":"writes","code":"max","params":{"max":100}}`},
		{name: "all that is wrong with every write", body: `{"writes":[1,{},{"op":"nope","table":"items"},` +
			`{"op":"create","table":2,"_version":1,"values":{"id":"a"}},{"op":"update","table":"items"},` +
			`{"op":"delete","table":"items","id":"a","_version":0,"values":{},"x":1}]}`,
			wantProblems: `{"path":"writes[0]","code":"type","params":{"type":"object"}},` +
				`{"path":"writes[1].op","code":"required"},{"path":"writes[1].table","code":"required"},` +
				`{"path":"writes[2].op","code":"values","params":{"values":["create","update","delete"]}},` +
				`{"path":"writes[3].table","code":"type","params":{"type":"text"}},{"path":"writes[3]._version","code":"unknown"},` +
				`{"path":"writes[3].id","code":"read_only"},` +
				`{"path":"writes[4].id","code":"required"},{"path":"writes[4]._version","code":"required"},{"path":"writes[4].values","code":"required"},` +
				`{"path":"writes[5]._version","code":"min","params":{"min":1}},{"path":"writes[5].values","code":"unknown"},{"path":"writes[5].x","code":"unknown"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			writes := &fakeWrites{}
			handler, _ := setupAPI(t, Config{Writes: writes})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/batch", c.body, nil))

			if c.wantProblems != "" {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				assert.JSONEq(t, problemsBody(c.wantProblems), rec.Body.String())
				assert.Empty(t, writes.writes)
				return
			}
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, `{"items":[{"id":"a"},{"id":"a"},null]}`, rec.Body.String())
			assert.Equal(t, c.want, writes.writes)
		})
	}
}

func Test_server_writes_failure(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantSingle string
		wantBatch  string
		batchCode  int
	}{
		{name: "an unknown table", err: store.ErrNoTable, wantStatus: http.StatusNotFound, wantSingle: `{"code":"not_found"}`,
			wantBatch: problemsBody(`{"path":"writes[1].table","code":"unknown"}`), batchCode: http.StatusBadRequest},
		{name: "an unknown record", err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantSingle: `{"code":"not_found"}`,
			wantBatch: `{"code":"not_found","write":1}`},
		{name: "a conflict", err: &store.ConflictError{Current: store.Record{"id": "a"}}, wantStatus: http.StatusConflict,
			wantSingle: `{"code":"conflict","params":{"current":{"id":"a"}}}`, wantBatch: `{"code":"conflict","params":{"current":{"id":"a"}},"write":1}`},
		{name: "problems", err: &store.InvalidError{Problems: []schema.Problem{{Path: "title", Code: schema.CodeRequired}}}, wantStatus: http.StatusBadRequest,
			wantSingle: problemsBody(`{"path":"title","code":"required"}`), wantBatch: problemsBody(`{"path":"writes[1].title","code":"required"}`)},
		{name: "a constraint nobody can explain", err: store.ErrConstraint, wantStatus: http.StatusBadRequest,
			wantSingle: `{"code":"invalid"}`, wantBatch: `{"code":"invalid","write":1}`},
		{name: "the refusal of a hook", err: &store.Refusal{Code: "locked"}, wantStatus: http.StatusUnprocessableEntity,
			wantSingle: `{"code":"locked"}`, wantBatch: `{"code":"locked","write":1}`},
		{name: "a write the user has no right to", err: store.ErrForbidden, wantStatus: http.StatusForbidden,
			wantSingle: `{"code":"forbidden"}`, wantBatch: `{"code":"forbidden","write":1}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Writes: &fakeWrites{err: &store.WriteError{Index: 1, Err: c.err}}})

			single := serve(handler, setupRequest(t, http.MethodPost, "/api/table/items", `{}`, nil))
			batch := serve(handler, setupRequest(t, http.MethodPost, "/api/batch",
				`{"writes":[{"op":"create","table":"items","values":{}}]}`, nil))

			assert.Equal(t, c.wantStatus, single.Code)
			assert.JSONEq(t, c.wantSingle, single.Body.String())
			if c.batchCode == 0 {
				c.batchCode = c.wantStatus
			}
			assert.Equal(t, c.batchCode, batch.Code)
			assert.JSONEq(t, c.wantBatch, batch.Body.String())
		})
	}
}

func Test_server_writes_access(t *testing.T) {
	routes := []struct {
		method, target string
	}{
		{http.MethodPost, "/api/table/items"},
		{http.MethodPatch, "/api/table/items/a"},
		{http.MethodDelete, "/api/table/items/a?_version=1"},
		{http.MethodPost, "/api/batch"},
	}
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
	}{
		{name: "visitor", caller: callerVisitor, wantStatus: http.StatusUnauthorized},
		{name: "unavailable provider", caller: callerUnavailable, wantStatus: http.StatusServiceUnavailable},
	}
	for _, route := range routes {
		for _, c := range cases {
			t.Run(route.method+" "+route.target+" "+c.name, func(t *testing.T) {
				writes := &fakeWrites{}
				handler, _ := setupAPI(t, Config{Writes: writes, SignIn: &fakeSignIn{caller: c.caller}})

				rec := serve(handler, setupRequest(t, route.method, route.target, `{}`, nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.Empty(t, writes.writes)
			})
		}
	}
}

func Test_server_writes_who(t *testing.T) {
	routes := []struct {
		method, target, body string
	}{
		{http.MethodPost, "/api/table/items", `{}`},
		{http.MethodPost, "/api/batch", `{"writes":[{"op":"delete","table":"items","id":"a","_version":1}]}`},
	}
	cases := []struct {
		name   string
		caller auth.Caller
		want   rules.Who
	}{
		{name: "administrator", caller: callerAdmin, want: rules.Who{Administrator: true, Roles: []string{"admin"}}},
		{name: "editor", caller: callerEditor, want: rules.Who{Roles: []string{"editor"}}},
		{name: "signed in without role", caller: callerStranger},
	}
	for _, route := range routes {
		for _, c := range cases {
			t.Run(route.target+" "+c.name, func(t *testing.T) {
				writes := &fakeWrites{}
				handler, _ := setupAPI(t, Config{Writes: writes, SignIn: &fakeSignIn{caller: c.caller}})

				rec := serve(handler, setupRequest(t, route.method, route.target, route.body, nil))

				assert.Less(t, rec.Code, http.StatusBadRequest)
				assert.Equal(t, c.want, writes.who)
			})
		}
	}
}

func Test_server_register_allow(t *testing.T) {
	cases := []struct {
		target string
		want   string
	}{
		{target: "/api/table/items", want: "GET, HEAD, POST"},
		{target: "/api/table/items/a", want: "GET, HEAD, PATCH, DELETE"},
		{target: "/api/batch", want: "POST"},
	}
	for _, c := range cases {
		t.Run(c.target, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{})

			rec := serve(handler, setupRequest(t, http.MethodPut, c.target, "", nil))

			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
			assert.Equal(t, c.want, rec.Header().Get("Allow"))
		})
	}
}
