package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/store"
)

func Test_server_main_change(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "the allows of the main API replaced", body: `{"version":3,"allows":{"items":["read"]}}`,
			caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"version":4}`},
		{name: "allows left out", body: `{"version":3}`, caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: problemsBody(`{"path":"allows","code":"required"}`)},
		{name: "allows that is a list", body: `{"version":3,"allows":[]}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"allows","code":"type","params":{"type":"object"}}`)},
		{name: "another key", body: `{"version":3,"allows":{},"x":1}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"x","code":"unknown"}`)},
		{name: "a visitor replaces the allows", body: `{"version":3,"allows":{}}`, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: apisUnauthenticated},
		{name: "a user who is not an administrator replaces the allows", body: `{"version":3,"allows":{}}`,
			caller: callerStranger, wantStatus: http.StatusForbidden, wantBody: apisForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupSchemaAPI(t, c.caller, &fakeSchema{})

			rec := serve(handler, setupRequest(t, http.MethodPut, "/api/apis/main", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_main_change_store(t *testing.T) {
	sch := &fakeSchema{}
	handler := setupSchemaAPI(t, callerAdmin, sch)

	serve(handler, setupRequest(t, http.MethodPut, "/api/apis/main", `{"version":3,"allows":{"items":["read"]}}`, nil))

	require.NotNil(t, sch.changed)
	assert.Equal(t, 3, sch.changed.Version)
	assert.Empty(t, sch.changed.API.API)
	assert.Equal(t, map[string][]string{"items": {"read"}}, sch.changed.API.Allows)
}

func Test_server_apis_rename(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		body       string
		caller     auth.Caller
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "a named API renamed", target: "/api/apis/shop/name", body: `{"version":3,"name":"store"}`,
			caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"version":4}`},
		{name: "a name left out", target: "/api/apis/shop/name", body: `{"version":3}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: problemsBody(`{"path":"name","code":"required"}`)},
		{name: "an unknown API renamed", target: "/api/apis/nope/name", body: `{"version":3,"name":"store"}`,
			caller: callerAdmin, err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a visitor renames a named API", target: "/api/apis/shop/name", body: `{"version":3,"name":"store"}`,
			caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: apisUnauthenticated},
		{name: "a user who is not an administrator renames a named API", target: "/api/apis/shop/name",
			body: `{"version":3,"name":"store"}`, caller: callerStranger, wantStatus: http.StatusForbidden,
			wantBody: apisForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupSchemaAPI(t, c.caller, &fakeSchema{err: c.err})

			rec := serve(handler, setupRequest(t, http.MethodPut, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_apis_rename_change(t *testing.T) {
	sch := &fakeSchema{}
	handler := setupSchemaAPI(t, callerAdmin, sch)

	serve(handler, setupRequest(t, http.MethodPut, "/api/apis/shop/name", `{"version":3,"name":"store"}`, nil))

	require.NotNil(t, sch.changed)
	assert.Equal(t, 3, sch.changed.Version)
	assert.Equal(t, "shop", sch.changed.API.API)
	require.NotNil(t, sch.changed.API.Rename)
	assert.Equal(t, "store", *sch.changed.API.Rename)
}

func Test_server_apis_rename_taken(t *testing.T) {
	cases := []struct {
		name      string
		base      string
		path      string
		wantTaken bool
	}{
		{name: "a function of the project under the new name", path: "/store/list", wantTaken: true},
		{name: "a function under a prefix", base: "/x", path: "/store/list"},
		{name: "a function under another name", path: "/other/list"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sch := &fakeSchema{}
			handler, _ := setupAPI(t, Config{BasePath: c.base, SignIn: &fakeSignIn{caller: callerAdmin},
				Schema:    sch,
				Functions: map[string]Function{"list": {Address: gen.Address{Method: http.MethodGet, Path: c.path}}}})

			rec := serve(handler, setupRequest(t, http.MethodPut, c.base+"/api/apis/shop/name",
				`{"version":3,"name":"store"}`, nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			require.NotNil(t, sch.changed)
			assert.Equal(t, c.wantTaken, sch.changed.API.Taken)
		})
	}
}
