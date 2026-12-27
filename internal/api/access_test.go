package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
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
		{name: "visitor is asked to sign in", caller: auth.Visitor, wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "stranger is forbidden", caller: auth.Stranger, wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "unavailable provider", caller: auth.Unavailable, wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
		{name: "administrator passes", caller: auth.Administrator, wantStatus: http.StatusOK, wantRun: true},
	}
	for _, route := range routes {
		for _, c := range cases {
			t.Run(route.name+" "+c.name, func(t *testing.T) {
				runs := 0
				handler, _ := setupAPI(t, Config{
					State:     countingState{runs: &runs},
					Functions: map[string]Function{"f": func(http.ResponseWriter, *http.Request) error { runs++; return nil }},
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
			signIn := &fakeSignIn{caller: auth.Visitor, handlers: auth.Handlers{Config: ok, Session: ok, Login: ok, Callback: ok, Logout: ok}}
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
		{name: "visitor", caller: auth.Visitor},
		{name: "stranger", caller: auth.Stranger},
		{name: "unavailable provider", caller: auth.Unavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := &fakeSignIn{caller: c.caller}
			handler, _ := setupAPI(t, Config{
				State:     fakeState{public: []string{"f"}},
				Functions: map[string]Function{"f": answerNothing},
				SignIn:    signIn,
			})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Zero(t, signIn.asked)
		})
	}
}

func Test_server_publicFunctionRead(t *testing.T) {
	state := &fakeState{}
	handler, _ := setupAPI(t, Config{
		State:     state,
		Functions: map[string]Function{"f": answerNothing},
		SignIn:    &fakeSignIn{caller: auth.Visitor},
	})

	before := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))
	state.public = []string{"f"}
	after := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

	assert.Equal(t, http.StatusUnauthorized, before.Code)
	assert.Equal(t, http.StatusOK, after.Code)
}

func Test_server_missingFunction(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "visitor is asked to sign in", caller: auth.Visitor, wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "stranger is forbidden", caller: auth.Stranger, wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "administrator gets not found", caller: auth.Administrator, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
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
