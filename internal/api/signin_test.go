package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
)

func Test_server_authSession(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		wantStatus int
		wantBody   string
		passed     bool
	}{
		{name: "unavailable provider answers unavailable", status: http.StatusServiceUnavailable, wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
		{name: "answer goes through", status: http.StatusOK, wantStatus: http.StatusOK, passed: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{handlers: auth.Handlers{Session: answerWith(c.status, "")}}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/auth/session", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.passed {
				assert.Equal(t, "body", rec.Body.String())
				return
			}
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_authLogin(t *testing.T) {
	cases := []struct {
		name         string
		status       int
		location     string
		wantStatus   int
		wantLocation string
		passed       bool
		query        string
	}{
		{name: "provider down is a failed sign-in back to the asked path", status: http.StatusServiceUnavailable, query: "?return_to=/x%3Fa%3D1", wantStatus: http.StatusFound, wantLocation: "/x?a=1&sign_in=failed"},
		{name: "bad request is an expired sign-in", status: http.StatusBadRequest, wantStatus: http.StatusFound, wantLocation: "/admin/?sign_in=expired"},
		{name: "forbidden is a refused sign-in", status: http.StatusForbidden, wantStatus: http.StatusFound, wantLocation: "/admin/?sign_in=refused"},
		{name: "server error is a failed sign-in", status: http.StatusInternalServerError, wantStatus: http.StatusFound, wantLocation: "/admin/?sign_in=failed"},
		{name: "bad gateway is a failed sign-in", status: http.StatusBadGateway, wantStatus: http.StatusFound, wantLocation: "/admin/?sign_in=failed"},
		{name: "redirect goes through", status: http.StatusFound, location: "/admin/x", wantStatus: http.StatusFound, wantLocation: "/admin/x", passed: true},
	}
	for _, route := range []string{"/api/auth/login", "/api/auth/callback"} {
		for _, c := range cases {
			t.Run(route+" "+c.name, func(t *testing.T) {
				handler := answerWith(c.status, c.location)
				handlers := auth.Handlers{Login: handler, Callback: handler}
				signIn := &fakeSignIn{handlers: handlers}
				api, _ := setupAPI(t, Config{SignIn: signIn})

				rec := serve(api, setupRequest(t, http.MethodGet, route+c.query, "", nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.Equal(t, c.wantLocation, rec.Header().Get("Location"))
				assert.NotEmpty(t, rec.Result().Cookies())
				if c.passed {
					assert.Equal(t, "body", rec.Body.String())
					return
				}
				assert.NotContains(t, rec.Body.String(), "body")
			})
		}
	}
}

func Test_server_authCallback_unset(t *testing.T) {
	handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{}})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/api/auth/callback", "", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"code":"not_found"}`, rec.Body.String())
}

func Test_server_authLogout(t *testing.T) {
	cases := []struct {
		name         string
		status       int
		location     string
		wantStatus   int
		wantLocation string
		wantBody     string
	}{
		{name: "redirect to the provider goes through", status: http.StatusFound, location: "https://id.example.test/end-session", wantStatus: http.StatusFound, wantLocation: "https://id.example.test/end-session"},
		{name: "cross-origin logout is refused", status: http.StatusForbidden, wantStatus: http.StatusForbidden, wantBody: `{"code":"origin_refused"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := &fakeSignIn{handlers: auth.Handlers{Logout: answerWith(c.status, c.location)}}
			handler, _ := setupAPI(t, Config{SignIn: signIn})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/auth/logout", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantLocation != "" {
				assert.Equal(t, c.wantLocation, rec.Header().Get("Location"))
			}
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}
