package api

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
)

const adminIndexContent = "<html>admin</html>"

func Test_server_serveAdmin(t *testing.T) {
	const policy = "default-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	cases := []struct {
		name         string
		admin        fstest.MapFS
		target       string
		wantStatus   int
		wantBody     string
		wantCache    string
		wantType     string
		wantPolicy   string
		wantLocation string
	}{
		{name: "root is the index", admin: setupAdmin(), target: "/_/", wantStatus: http.StatusOK, wantPolicy: policy, wantBody: adminIndexContent, wantCache: "no-cache", wantType: "text/html"},
		{name: "a page is the index", admin: setupAdmin(), target: "/_/some/page", wantStatus: http.StatusOK, wantPolicy: policy, wantBody: adminIndexContent, wantCache: "no-cache", wantType: "text/html"},
		{name: "an asset is served immutable", admin: setupAdmin(), target: "/_/assets/a.js", wantStatus: http.StatusOK, wantPolicy: policy, wantBody: "console.log('a')", wantCache: "public, max-age=31536000, immutable", wantType: "javascript"},
		{name: "a missing file is not found", admin: setupAdmin(), target: "/_/missing.js", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`, wantCache: "no-store", wantType: "application/json"},
		{name: "a directory has no listing", admin: setupAdmin(), target: "/_/assets", wantStatus: http.StatusOK, wantPolicy: policy, wantBody: adminIndexContent, wantCache: "no-cache", wantType: "text/html"},
		{name: "no trailing slash redirects", admin: setupAdmin(), target: "/_", wantStatus: http.StatusTemporaryRedirect, wantLocation: "/_/"},
		{name: "a path leaving the admin is not served", admin: setupAdmin(), target: "/_/../secret.txt", wantStatus: http.StatusTemporaryRedirect, wantLocation: "/secret.txt"},
		{name: "without index, root is not found", admin: fstest.MapFS{"assets/a.js": {Data: []byte("x")}}, target: "/_/", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`, wantCache: "no-store", wantType: "application/json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Admin: c.admin})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.Equal(t, c.wantBody, rec.Body.String())
			}
			assert.Equal(t, c.wantCache, rec.Header().Get("Cache-Control"))
			if c.wantStatus == http.StatusOK || c.wantStatus == http.StatusNotFound {
				assert.Equal(t, c.wantPolicy, rec.Header().Get("Content-Security-Policy"))
			}
			assert.Contains(t, rec.Header().Get("Content-Type"), c.wantType)
			if c.wantLocation != "" {
				assert.Equal(t, c.wantLocation, rec.Header().Get("Location"))
			}
		})
	}
}

func Test_server_serveAdmin_formAction(t *testing.T) {
	cases := []struct {
		name       string
		origin     string
		wantAction string
	}{
		{name: "without a provider the form goes to the instance alone", wantAction: "form-action 'self';"},
		{name: "with a provider the logout may go to it", origin: "https://id.example.test", wantAction: "form-action 'self' https://id.example.test;"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Admin: setupAdmin(), SignIn: &fakeSignIn{caller: auth.Visitor, origin: c.origin}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/_/", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Security-Policy"), c.wantAction)
		})
	}
}

func Test_server_serveAdmin_methodRefused(t *testing.T) {
	handler, _ := setupAPI(t, Config{Admin: setupAdmin()})

	rec := serve(handler, setupRequest(t, http.MethodPost, "/_/", "", nil))

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Equal(t, "GET, HEAD", rec.Header().Get("Allow"))
}
