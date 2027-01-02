package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_New(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		host       string
		headers    map[string]string
		wantStatus int
	}{
		{name: "answer", method: http.MethodGet, target: "/api/version", wantStatus: http.StatusOK},
		{name: "not found", method: http.MethodGet, target: "/api/nope", wantStatus: http.StatusNotFound},
		{name: "method refused", method: http.MethodPost, target: "/api/status", wantStatus: http.StatusMethodNotAllowed},
		{name: "admin", method: http.MethodGet, target: "/admin/", wantStatus: http.StatusOK},
		{name: "host refused", method: http.MethodGet, target: "/api/version", host: "example.test", wantStatus: http.StatusForbidden},
		{name: "origin refused", method: http.MethodPost, target: "/api/rpc/f", headers: map[string]string{"Sec-Fetch-Site": "cross-site"}, wantStatus: http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{
				State:     fakeState{},
				Functions: map[string]Function{"f": {Serve: answerNothing}},
				Admin:     setupAdmin(),
				GuardHost: true,
			})
			req := setupRequest(t, c.method, c.target, "", c.headers)
			if c.host != "" {
				req.Host = c.host
			}

			rec := serve(handler, req)

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			assert.Equal(t, "same-origin", rec.Header().Get("Referrer-Policy"))
			assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
		})
	}
}

func Test_server_mux(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantAllow  string
		wantBody   string
	}{
		{name: "function is POST only", method: http.MethodGet, target: "/api/rpc/x", wantStatus: http.StatusMethodNotAllowed, wantAllow: "POST", wantBody: `{"code":"method_not_allowed"}`},
		{name: "status is GET and HEAD", method: http.MethodPost, target: "/api/status", wantStatus: http.StatusMethodNotAllowed, wantAllow: "GET, HEAD", wantBody: `{"code":"method_not_allowed"}`},
		{name: "version is GET and HEAD", method: http.MethodDelete, target: "/api/version", wantStatus: http.StatusMethodNotAllowed, wantAllow: "GET, HEAD", wantBody: `{"code":"method_not_allowed"}`},
		{name: "unknown function", method: http.MethodPost, target: "/api/rpc/missing", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "unknown API route", method: http.MethodGet, target: "/api/nope", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "root", method: http.MethodGet, target: "/", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Functions: map[string]Function{"x": {Serve: answerNothing}}})

			rec := serve(handler, setupRequest(t, c.method, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantAllow, rec.Header().Get("Allow"))
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		})
	}
}
