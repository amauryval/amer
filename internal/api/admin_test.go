package api

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/settings"
)

const (
	adminIndexContent = "<html>admin</html>"
	exactPolicy       = "default-src 'self'; connect-src 'self'; img-src 'self' data: blob:; worker-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	mapPolicy         = "default-src 'self'; connect-src 'self' https://tiles.openfreemap.org; img-src 'self' data: blob: https://tiles.openfreemap.org; worker-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	mapProviderPolicy = "default-src 'self'; connect-src 'self' https://tiles.openfreemap.org; img-src 'self' data: blob: https://tiles.openfreemap.org; worker-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self' https://id.example.test; frame-ancestors 'none'"
)

func Test_server_serveAdmin(t *testing.T) {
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
		{name: "root is the index", admin: setupAdmin(), target: "/admin/", wantStatus: http.StatusOK, wantPolicy: exactPolicy, wantBody: adminIndexContent, wantCache: "no-cache", wantType: "text/html"},
		{name: "a page is the index", admin: setupAdmin(), target: "/admin/some/page", wantStatus: http.StatusOK, wantPolicy: exactPolicy, wantBody: adminIndexContent, wantCache: "no-cache", wantType: "text/html"},
		{name: "an asset is served immutable", admin: setupAdmin(), target: "/admin/assets/a.js", wantStatus: http.StatusOK, wantPolicy: exactPolicy, wantBody: "console.log('a')", wantCache: "public, max-age=31536000, immutable", wantType: "javascript"},
		{name: "a missing file is not found", admin: setupAdmin(), target: "/admin/missing.js", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`, wantCache: "no-store", wantType: "application/json"},
		{name: "a directory has no listing", admin: setupAdmin(), target: "/admin/assets", wantStatus: http.StatusOK, wantPolicy: exactPolicy, wantBody: adminIndexContent, wantCache: "no-cache", wantType: "text/html"},
		{name: "the old address is not an alias without a project front", admin: setupAdmin(), target: "/_/", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`, wantCache: "no-store", wantType: "application/json"},
		{name: "no trailing slash redirects", admin: setupAdmin(), target: "/admin", wantStatus: http.StatusTemporaryRedirect, wantLocation: "/admin/"},
		{name: "a path leaving the admin is not served", admin: setupAdmin(), target: "/admin/../secret.txt", wantStatus: http.StatusTemporaryRedirect, wantLocation: "/secret.txt"},
		{name: "without index, root is not found", admin: fstest.MapFS{"assets/a.js": {Data: []byte("x")}}, target: "/admin/", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`, wantCache: "no-store", wantType: "application/json"},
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
			handler, _ := setupAPI(t, Config{Admin: setupAdmin(), SignIn: &fakeSignIn{caller: callerVisitor, origin: c.origin}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/admin/", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Security-Policy"), c.wantAction)
		})
	}
}

func Test_server_serveAdmin_methodRefused(t *testing.T) {
	handler, _ := setupAPI(t, Config{Admin: setupAdmin()})

	rec := serve(handler, setupRequest(t, http.MethodPost, "/admin/", "", nil))

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Equal(t, "GET, HEAD", rec.Header().Get("Allow"))
}

func Test_server_serveAdmin_mapPolicy(t *testing.T) {
	cases := []struct {
		name       string
		origin     string
		settingsOf Settings
		wantPolicy string
	}{
		{name: "without settings", wantPolicy: exactPolicy},
		{name: "a map style of none", settingsOf: &fakeSettings{values: settings.Values{MapStyle: ""}}, wantPolicy: exactPolicy},
		{name: "the default map style", settingsOf: &fakeSettings{values: settings.Default()}, wantPolicy: mapPolicy},
		{name: "the default map style with a provider", origin: "https://id.example.test", settingsOf: &fakeSettings{values: settings.Default()}, wantPolicy: mapProviderPolicy},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Admin: setupAdmin(), Settings: c.settingsOf, SignIn: &fakeSignIn{caller: callerVisitor, origin: c.origin}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/admin/", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantPolicy, rec.Header().Get("Content-Security-Policy"))
		})
	}
}

func Test_server_serveAdmin_changed(t *testing.T) {
	settingsOf := &fakeSettings{values: settings.Default()}
	handler, _ := setupAPI(t, Config{Admin: setupAdmin(), Settings: settingsOf})

	first := serve(handler, setupRequest(t, http.MethodGet, "/admin/", "", nil))
	settingsOf.values = settings.Values{MapStyle: ""}
	second := serve(handler, setupRequest(t, http.MethodGet, "/admin/", "", nil))

	assert.Equal(t, mapPolicy, first.Header().Get("Content-Security-Policy"))
	assert.Equal(t, exactPolicy, second.Header().Get("Content-Security-Policy"))
}

func Test_server_serveAdmin_worker(t *testing.T) {
	cases := []struct {
		name      string
		headers   map[string]string
		wantCache string
	}{
		{name: "a worker gets the asset uncached", headers: map[string]string{"Sec-Fetch-Dest": "worker"}, wantCache: "no-cache"},
		{name: "a script gets the asset immutable", headers: map[string]string{"Sec-Fetch-Dest": "script"}, wantCache: "public, max-age=31536000, immutable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Admin: setupAdmin()})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/admin/assets/a.js", "", c.headers))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantCache, rec.Header().Get("Cache-Control"))
		})
	}
}
