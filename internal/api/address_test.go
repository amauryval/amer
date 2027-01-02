package api

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func setupPublic(functions map[string]Function) *fakeSchema {
	access := map[string]schema.FunctionAccess{}
	for name := range functions {
		access[name] = schema.FunctionAccess{Public: true}
	}
	return &fakeSchema{functions: access}
}

func addressedFunction(serve func(http.ResponseWriter, *http.Request) error, method, path string) map[string]Function {
	return map[string]Function{"one": {Serve: serve, Address: gen.Address{Method: method, Path: path}}}
}

func writePathValue(w http.ResponseWriter, r *http.Request) error {
	_, err := io.WriteString(w, r.PathValue("id"))
	return err
}

func writeLiteral(w http.ResponseWriter, _ *http.Request) error {
	_, err := io.WriteString(w, "literal")
	return err
}

func Test_ParseAddress(t *testing.T) {
	cases := []struct {
		name    string
		taken   []string
		address string
		wantErr bool
	}{
		{name: "parameter", address: "GET /orders/{id}"},
		{name: "root", address: "POST /"},
		{name: "rest of the path", address: "GET /{path...}"},
		{name: "literal beside a parameter", taken: []string{"GET /orders/{id}"}, address: "GET /orders/new"},
		{name: "same path with another method", taken: []string{"GET /x"}, address: "POST /x"},
		{name: "method HEAD", address: "HEAD /x", wantErr: true},
		{name: "method in lower case", address: "get /x", wantErr: true},
		{name: "no method", address: "/x", wantErr: true},
		{name: "path without a slash", address: "GET example.com/x", wantErr: true},
		{name: "API route", address: "GET /api/x", wantErr: true},
		{name: "admin route", address: "GET /admin/x", wantErr: true},
		{name: "underscore route", address: "GET /_/items"},
		{name: "websocket route", address: "GET /ws", wantErr: true},
		{name: "websocket route below", address: "GET /ws/a", wantErr: true},
		{name: "escaped API route", address: "GET /%61pi/x", wantErr: true},
		{name: "malformed wildcard", address: "GET /x/{", wantErr: true},
		{name: "wildcard overlapping a parameter", taken: []string{"GET /a/{id}"}, address: "GET /a/{x}", wantErr: true},
		{name: "pattern overlapping another", taken: []string{"GET /a/{x}/b"}, address: "GET /a/c/{y}", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			taken := http.NewServeMux()
			for _, address := range c.taken {
				_, err := ParseAddress(taken, "", address)
				require.NoError(t, err)
			}

			_, err := ParseAddress(taken, "", c.address)

			if c.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func Test_ParseAddress_base(t *testing.T) {
	cases := []struct {
		name    string
		base    string
		address string
		wantErr bool
	}{
		{name: "API route outside the prefix", base: "/amer", address: "GET /api/orders"},
		{name: "wildcard outside the prefix", base: "/amer", address: "GET /{x}/y"},
		{name: "the prefix itself", base: "/amer", address: "GET /amer", wantErr: true},
		{name: "under the prefix", base: "/amer", address: "GET /amer/x", wantErr: true},
		{name: "escaped prefix", base: "/amer", address: "GET /%61mer/x", wantErr: true},
		{name: "sibling of the prefix", base: "/amer", address: "GET /amerx"},
		{name: "API route without a prefix", address: "GET /api/x", wantErr: true},
		{name: "admin route without a prefix", address: "GET /admin/x", wantErr: true},
		{name: "websocket route without a prefix", address: "GET /ws", wantErr: true},
		{name: "underscore route outside the prefix", base: "/amer", address: "GET /_/items"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseAddress(http.NewServeMux(), c.base, c.address)

			if c.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func Test_server_addressed(t *testing.T) {
	functions := map[string]Function{
		"one":     {Serve: writePathValue, Address: gen.Address{Method: http.MethodGet, Path: "/orders/{id}"}},
		"literal": {Serve: writeLiteral, Address: gen.Address{Method: http.MethodGet, Path: "/orders/new"}},
	}
	handler, _ := setupAPI(t, Config{Schema: setupPublic(functions), Functions: functions})
	cases := []struct {
		name     string
		method   string
		target   string
		wantBody string
	}{
		{name: "path value is read", method: http.MethodGet, target: "/orders/42", wantBody: "42"},
		{name: "literal path is served by its own function", method: http.MethodGet, target: "/orders/new", wantBody: "literal"},
		{name: "HEAD follows GET", method: http.MethodHead, target: "/orders/42"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(handler, setupRequest(t, c.method, c.target, "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			if c.wantBody != "" {
				assert.Equal(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_addressedFailure(t *testing.T) {
	cases := []struct {
		name       string
		functions  map[string]Function
		guard      bool
		method     string
		target     string
		body       string
		headers    map[string]string
		wantStatus int
		wantAllow  string
		wantBody   string
	}{
		{name: "method not taken", functions: addressedFunction(answerNothing, http.MethodGet, "/orders/{id}"),
			method: http.MethodDelete, target: "/orders/42", wantStatus: http.StatusMethodNotAllowed, wantAllow: "GET, HEAD", wantBody: `{"code":"method_not_allowed"}`},
		{name: "unknown path", functions: addressedFunction(answerNothing, http.MethodGet, "/orders/{id}"),
			method: http.MethodGet, target: "/nothing", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "function called by its name is not found", functions: addressedFunction(answerNothing, http.MethodGet, "/orders/{id}"),
			method: http.MethodPost, target: "/api/rpc/one", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "refusal answered with its code", functions: addressedFunction(failWith(&store.Refusal{Code: "locked"}), http.MethodPost, "/orders"),
			method: http.MethodPost, target: "/orders", wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"locked"}`},
		{name: "panic answered internal", functions: addressedFunction(func(http.ResponseWriter, *http.Request) error { panic("boom") }, http.MethodPost, "/orders"),
			method: http.MethodPost, target: "/orders", wantStatus: http.StatusInternalServerError, wantBody: `{"code":"internal"}`},
		{name: "body over the limit", functions: addressedFunction(readBody, http.MethodPost, "/orders"),
			method: http.MethodPost, target: "/orders", body: strings.Repeat("a", maxBodyBytes+1), wantStatus: http.StatusRequestEntityTooLarge, wantBody: `{"code":"too_large"}`},
		{name: "cross-site POST refused", functions: addressedFunction(answerNothing, http.MethodPost, "/orders"), guard: true,
			method: http.MethodPost, target: "/orders", headers: map[string]string{"Sec-Fetch-Site": "cross-site"}, wantStatus: http.StatusForbidden, wantBody: `{"code":"origin_refused"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Schema: setupPublic(c.functions), Functions: c.functions, GuardHost: c.guard})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, c.headers))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantAllow, rec.Header().Get("Allow"))
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_addressedAccess(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "nothing said: a visitor is asked to sign in", caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "nothing said: a user is forbidden", caller: callerStranger, wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "nothing said: the administrator calls", caller: callerAdmin, wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{
				Functions: addressedFunction(answerNothing, http.MethodGet, "/orders/{id}"),
				SignIn:    &fakeSignIn{caller: c.caller},
			})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/orders/42", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_addressedCatchAll(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
		wantRuns   int
	}{
		{name: "API route is not the project's", target: "/api/nope", wantStatus: http.StatusNotFound},
		{name: "websocket route is the hub's", target: "/ws", wantStatus: http.StatusOK},
		{name: "websocket route below is not the project's", target: "/ws/a", wantStatus: http.StatusNotFound},
		{name: "other paths reach the project", target: "/anything", wantStatus: http.StatusOK, wantRuns: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			runs := 0
			functions := addressedFunction(func(w http.ResponseWriter, _ *http.Request) error {
				runs++
				_, err := io.WriteString(w, "caught")
				return err
			}, http.MethodGet, "/{path...}")
			handler, _ := setupAPI(t, Config{Schema: setupPublic(functions), Functions: functions, Hub: &fakeHub{}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantRuns, runs)
		})
	}
}
