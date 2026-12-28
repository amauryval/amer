package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type countingState struct {
	fakeState
	runs *int
}

func (s countingState) Status(ctx context.Context) (store.Status, error) {
	*s.runs++
	return s.fakeState.Status(ctx)
}

func Test_server_adminAccess(t *testing.T) {
	routes := []struct {
		name   string
		method string
		target string
	}{
		{name: "status", method: http.MethodGet, target: "/api/status"},
		{name: "rpc", method: http.MethodPost, target: "/api/rpc/f"},
	}
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
		wantRun    bool
	}{
		{name: "visitor is asked to sign in", caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "stranger is forbidden", caller: callerStranger, wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "unavailable provider", caller: callerUnavailable, wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
		{name: "administrator passes", caller: callerAdmin, wantStatus: http.StatusOK, wantRun: true},
	}
	for _, route := range routes {
		for _, c := range cases {
			t.Run(route.name+" "+c.name, func(t *testing.T) {
				runs := 0
				handler, _ := setupAPI(t, Config{
					State:     countingState{runs: &runs},
					Functions: map[string]Function{"f": {Serve: func(http.ResponseWriter, *http.Request) error { runs++; return nil }}},
					SignIn:    &fakeSignIn{caller: c.caller},
				})

				rec := serve(handler, setupRequest(t, route.method, route.target, "", nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				if c.wantBody != "" {
					assert.JSONEq(t, c.wantBody, rec.Body.String())
				}
				assert.Equal(t, c.wantRun, runs == 1)
			})
		}
	}
}

func Test_server_publicAccess(t *testing.T) {
	cases := []struct {
		name   string
		method string
		target string
	}{
		{name: "version", method: http.MethodGet, target: "/api/version"},
		{name: "auth config", method: http.MethodGet, target: "/api/auth/config"},
		{name: "auth session", method: http.MethodGet, target: "/api/auth/session"},
		{name: "auth login", method: http.MethodGet, target: "/api/auth/login"},
		{name: "auth callback", method: http.MethodGet, target: "/api/auth/callback"},
		{name: "auth logout", method: http.MethodPost, target: "/api/auth/logout"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok := answerWith(http.StatusOK, "")
			signIn := &fakeSignIn{caller: callerVisitor, handlers: auth.Handlers{Config: ok, Session: ok, Login: ok, Callback: ok, Logout: ok}}
			handler, _ := setupAPI(t, Config{SignIn: signIn})

			rec := serve(handler, setupRequest(t, c.method, c.target, "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Zero(t, signIn.asked)
		})
	}
}

func Test_server_publicFunction(t *testing.T) {
	cases := []struct {
		name   string
		caller auth.Caller
	}{
		{name: "visitor", caller: callerVisitor},
		{name: "stranger", caller: callerStranger},
		{name: "unavailable provider", caller: callerUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := &fakeSignIn{caller: c.caller}
			handler, _ := setupAPI(t, Config{
				Schema:    &fakeSchema{functions: map[string]schema.FunctionAccess{"f": {Public: true}}},
				Functions: map[string]Function{"f": {Serve: answerNothing}},
				SignIn:    signIn,
			})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Zero(t, signIn.asked)
		})
	}
}

func Test_server_publicFunctionRead(t *testing.T) {
	fake := &fakeSchema{}
	handler, _ := setupAPI(t, Config{
		Schema:    fake,
		Functions: map[string]Function{"f": {Serve: answerNothing}},
		SignIn:    &fakeSignIn{caller: callerVisitor},
	})

	before := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))
	fake.functions = map[string]schema.FunctionAccess{"f": {Public: true}}
	after := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

	assert.Equal(t, http.StatusUnauthorized, before.Code)
	assert.Equal(t, http.StatusOK, after.Code)
}

func Test_server_functionAccess(t *testing.T) {
	const (
		forbidden       = `{"code":"forbidden"}`
		unauthenticated = `{"code":"unauthenticated"}`
		unavailable     = `{"code":"unavailable"}`
	)
	users := schema.FunctionAccess{Users: true}
	roles := schema.FunctionAccess{Roles: []string{"Editor"}}
	cases := []struct {
		name       string
		access     schema.FunctionAccess
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "nothing said: a visitor is asked to sign in", caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "nothing said: a user is forbidden", caller: callerStranger, wantStatus: http.StatusForbidden, wantBody: forbidden},
		{name: "nothing said: the administrator calls", caller: callerAdmin, wantStatus: http.StatusOK},
		{name: "nothing said: an unavailable provider answers unavailable", caller: callerUnavailable, wantStatus: http.StatusServiceUnavailable, wantBody: unavailable},
		{name: "users: a visitor is asked to sign in", access: users, caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "users: a user without a role calls", access: users, caller: callerStranger, wantStatus: http.StatusOK},
		{name: "users: the administrator calls", access: users, caller: callerAdmin, wantStatus: http.StatusOK},
		{name: "users: an unavailable provider answers unavailable", access: users, caller: callerUnavailable, wantStatus: http.StatusServiceUnavailable, wantBody: unavailable},
		{name: "roles: a visitor is asked to sign in", access: roles, caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "roles: a user with another role is forbidden", access: roles, caller: auth.Caller{Kind: auth.SignedIn, Roles: []string{"viewer"}}, wantStatus: http.StatusForbidden, wantBody: forbidden},
		{name: "roles: a user holding the role calls", access: roles, caller: callerEditor, wantStatus: http.StatusOK},
		{name: "roles: the administrator calls", access: roles, caller: callerAdmin, wantStatus: http.StatusOK},
		{name: "roles: an unavailable provider answers unavailable", access: roles, caller: callerUnavailable, wantStatus: http.StatusServiceUnavailable, wantBody: unavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{
				Schema:    &fakeSchema{functions: map[string]schema.FunctionAccess{"f": c.access}},
				Functions: map[string]Function{"f": {Serve: answerNothing}},
				SignIn:    &fakeSignIn{caller: c.caller},
			})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_missingFunction(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "visitor is asked to sign in", caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "stranger is forbidden", caller: callerStranger, wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "administrator gets not found", caller: callerAdmin, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: c.caller}})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/missing", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}
