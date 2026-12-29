package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/gen"
)

const (
	apisUnauthenticated = `{"code":"unauthenticated"}`
	apisForbidden       = `{"code":"forbidden"}`
)

func Test_server_apis_list(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "the APIs", caller: callerAdmin, wantStatus: http.StatusOK},
		{name: "a visitor", caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: apisUnauthenticated},
		{name: "a user who is not an administrator", caller: callerStranger, wantStatus: http.StatusForbidden,
			wantBody: apisForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: c.caller}, Schema: &fakeSchema{},
				Versions: &fakeVersions{}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/apis", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_apis_create(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "a named API made", body: `{"version":1,"name":"shop","tables":[]}`, caller: callerAdmin,
			wantStatus: http.StatusCreated, wantBody: `{"name":"shop","current":"v1","version":2}`},
		{name: "a name missing", body: `{"version":1,"tables":[]}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"name","code":"required"}]}}`},
		{name: "tables missing", body: `{"version":1,"name":"shop"}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"tables","code":"required"}]}}`},
		{name: "an unknown key", body: `{"version":1,"name":"shop","tables":[],"z":1}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"z","code":"unknown"}]}}`},
		{name: "a visitor", body: `{"version":1,"name":"shop","tables":[]}`, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: apisUnauthenticated},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: c.caller}, Schema: &fakeSchema{},
				Versions: &fakeVersions{}})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/apis", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_apis_taken(t *testing.T) {
	cases := []struct {
		name      string
		base      string
		path      string
		wantTaken bool
	}{
		{name: "a function of the project under the name", path: "/shop/list", wantTaken: true},
		{name: "a function under a prefix", base: "/x", path: "/shop/list"},
		{name: "a function under a wildcard", path: "/{any}/list"},
		{name: "a function under another name", path: "/other/shop"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			versions := &fakeVersions{}
			handler, _ := setupAPI(t, Config{BasePath: c.base, SignIn: &fakeSignIn{caller: callerAdmin},
				Schema: &fakeSchema{}, Versions: versions,
				Functions: map[string]Function{"list": {Address: gen.Address{Method: http.MethodGet, Path: c.path}}}})

			rec := serve(handler, setupRequest(t, http.MethodPost, c.base+"/api/apis",
				`{"version":1,"name":"shop","tables":[]}`, nil))

			assert.Equal(t, http.StatusCreated, rec.Code)
			assert.Equal(t, c.wantTaken, versions.created.API.Taken)
		})
	}
}

func Test_server_apis_change(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "a named API replaced", method: http.MethodPut, target: "/api/apis/shop",
			body: `{"version":1,"tables":[]}`, caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"version":2}`},
		{name: "a visitor replaces a named API", method: http.MethodPut, target: "/api/apis/shop",
			body: `{"version":1,"tables":[]}`, caller: callerVisitor, wantStatus: http.StatusUnauthorized,
			wantBody: apisUnauthenticated},
		{name: "a named API deleted", method: http.MethodDelete, target: "/api/apis/shop?version=1",
			caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"version":2}`},
		{name: "a user who is not an administrator deletes a named API", method: http.MethodDelete,
			target: "/api/apis/shop?version=1", caller: callerStranger, wantStatus: http.StatusForbidden,
			wantBody: apisForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupSchemaAPI(t, c.caller, &fakeSchema{})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}
