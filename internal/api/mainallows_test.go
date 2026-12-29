package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
)

type mainSchema struct {
	*fakeSchema
	tables map[string]*schema.Table
}

func (s mainSchema) Current() (*schema.Schema, int) {
	return &schema.Schema{Tables: s.tables}, 7
}

func setupMain(t *testing.T, caller auth.Caller, writes *fakeWrites) http.Handler {
	t.Helper()
	tables := map[string]*schema.Table{
		"things": {Name: "things", API: true, Allows: []string{schema.OpCreate}},
		"shelf":  {Name: "shelf", API: true, Allows: []string{schema.OpRead}},
		"items":  {Name: "items", API: true},
	}
	handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: caller},
		Schema:  mainSchema{fakeSchema: &fakeSchema{}, tables: tables},
		Records: &fakeRecords{}, Writes: writes, Versions: &fakeVersions{}})
	return handler
}

func Test_server_main_allows(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "a record created the main API does not allow", method: http.MethodPost, target: "/api/table/shelf",
			body: `{"name":"x"}`, caller: callerAdmin, wantStatus: http.StatusMethodNotAllowed,
			wantBody: `{"code":"method_not_allowed"}`},
		{name: "a record created lifted for the administrator", method: http.MethodPost,
			target: "/api/table/shelf?as=admin", body: `{"name":"x"}`, caller: callerAdmin,
			wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "a record patched the main API does not allow", method: http.MethodPatch,
			target: "/api/table/things/x", body: `{"_version":1,"name":"y"}`, caller: callerAdmin,
			wantStatus: http.StatusMethodNotAllowed, wantBody: `{"code":"method_not_allowed"}`},
		{name: "a record patched lifted for the administrator", method: http.MethodPatch,
			target: "/api/table/things/x?as=admin", body: `{"_version":1,"name":"y"}`, caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"a"}}`},
		{name: "a record deleted the main API does not allow", method: http.MethodDelete,
			target: "/api/table/things/x?_version=1", caller: callerAdmin, wantStatus: http.StatusMethodNotAllowed,
			wantBody: `{"code":"method_not_allowed"}`},
		{name: "a record deleted lifted for the administrator", method: http.MethodDelete,
			target: "/api/table/things/x?_version=1&as=admin", caller: callerAdmin, wantStatus: http.StatusNoContent},
		{name: "a version under as is not lifted", method: http.MethodPost, target: "/api/v2/table/shelf?as=admin",
			body: `{"name":"x"}`, caller: callerAdmin, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a user asks as the administrator", method: http.MethodGet, target: "/api/table/things?as=admin",
			caller: callerStranger, wantStatus: http.StatusForbidden},
		{name: "a visitor asks as the administrator", method: http.MethodPost, target: "/api/table/shelf?as=admin",
			body: `{}`, caller: callerVisitor, wantStatus: http.StatusUnauthorized},
		{name: "an unknown as on a write", method: http.MethodPost, target: "/api/table/shelf?as=nobody", body: `{}`,
			caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"as","code":"unknown"}`)},
		{name: "a repeated as on a write", method: http.MethodPost, target: "/api/table/shelf?as=admin&as=admin",
			body: `{}`, caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"as","code":"duplicate"}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupMain(t, c.caller, &fakeWrites{})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_main_batch(t *testing.T) {
	const batch = `{"writes":[{"op":"create","table":"items","values":{"name":"x"}},` +
		`{"op":"create","table":"shelf","values":{"name":"y"}}]}`
	cases := []struct {
		name       string
		target     string
		wantStatus int
		wantWrites int
	}{
		{name: "a batch the main API does not allow", target: "/api/batch", wantStatus: http.StatusMethodNotAllowed},
		{name: "a batch lifted for the administrator", target: "/api/batch?as=admin", wantStatus: http.StatusOK,
			wantWrites: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			writes := &fakeWrites{}

			rec := serve(setupMain(t, callerAdmin, writes), setupRequest(t, http.MethodPost, c.target, batch, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Len(t, writes.writes, c.wantWrites)
		})
	}
}

func Test_server_main_as_named(t *testing.T) {
	n := setupAllowing([]string{schema.OpRead}, true)
	writes := &fakeWrites{}
	n.writes = writes

	rec := serve(n.handler(t), setupRequest(t, http.MethodPost, "/shop/api/table/things?as=admin",
		`{"name":"x"}`, nil))

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Nil(t, writes.writes)
}
