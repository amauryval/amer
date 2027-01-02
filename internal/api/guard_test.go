package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_server_hostGuard(t *testing.T) {
	cases := []struct {
		name    string
		host    string
		guard   bool
		refused bool
	}{
		{name: "localhost", host: "localhost", guard: true},
		{name: "localhost upper case with port", host: "LOCALHOST:3000", guard: true},
		{name: "127.0.0.1 with port", host: "127.0.0.1:3000", guard: true},
		{name: "another loopback address", host: "127.0.0.2", guard: true},
		{name: "::1 with port", host: "[::1]:3000", guard: true},
		{name: "::1 without port", host: "[::1]", guard: true},
		{name: "another name", host: "example.test", guard: true, refused: true},
		{name: "a name ending like a loopback one", host: "127.0.0.1.example.test", guard: true, refused: true},
		{name: "a private address", host: "10.0.0.1", guard: true, refused: true},
		{name: "empty host", host: "", guard: true, refused: true},
		{name: "another name without the guard", host: "example.test", guard: false},
	}
	for _, c := range cases {
		for _, target := range []string{"/api/version", "/admin/"} {
			t.Run(c.name+" "+target, func(t *testing.T) {
				handler, _ := setupAPI(t, Config{Admin: setupAdmin(), GuardHost: c.guard})
				req := setupRequest(t, http.MethodGet, target, "", nil)
				req.Host = c.host

				rec := serve(handler, req)

				if c.refused {
					assert.Equal(t, http.StatusForbidden, rec.Code)
					assert.JSONEq(t, `{"code":"host_refused"}`, rec.Body.String())
					return
				}
				assert.Equal(t, http.StatusOK, rec.Code)
			})
		}
	}
}

func Test_server_originGuard(t *testing.T) {
	cases := []struct {
		name        string
		method      string
		headers     map[string]string
		wantRefused bool
	}{
		{name: "cross-site POST", method: http.MethodPost, headers: map[string]string{"Sec-Fetch-Site": "cross-site"}, wantRefused: true},
		{name: "POST from another origin", method: http.MethodPost, headers: map[string]string{"Origin": "https://example.test"}, wantRefused: true},
		{name: "same-origin POST", method: http.MethodPost, headers: map[string]string{"Sec-Fetch-Site": "same-origin"}},
		{name: "POST without origin headers", method: http.MethodPost},
		{name: "cross-site GET", method: http.MethodGet, headers: map[string]string{"Sec-Fetch-Site": "cross-site"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Functions: map[string]Function{"f": {Serve: answerNothing}}})
			target := "/api/rpc/f"
			if c.method == http.MethodGet {
				target = "/api/version"
			}

			rec := serve(handler, setupRequest(t, c.method, target, "", c.headers))

			if c.wantRefused {
				assert.Equal(t, http.StatusForbidden, rec.Code)
				assert.JSONEq(t, `{"code":"origin_refused"}`, rec.Body.String())
				return
			}
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}
