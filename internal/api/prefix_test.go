package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const testBase = "/tools/amer"

func setupOrders() map[string]Function {
	return map[string]Function{"orders": {Serve: answerText("orders"), Address: gen.Address{Method: http.MethodGet, Path: "/api/orders"}}}
}

func setupAddressedAdmin() fstest.MapFS {
	return fstest.MapFS{
		"index.html":  {Data: []byte(`<script src="./assets/a.js"></script>`)},
		"assets/a.js": {Data: []byte(`console.log("./x")`)},
	}
}

func setupPrefixedLimit(t *testing.T) http.Handler {
	t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	config := limitedConfig(&fakeSignIn{caller: callerAdmin})
	config.BasePath = testBase
	handler := setupLimited(t, &now, limitRate, config)
	for range limitRate {
		rec := serve(handler, requestFrom(t, http.MethodGet, testBase+"/api/version", limitAddress))
		require.Equal(t, http.StatusOK, rec.Code)
	}
	return handler
}

func Test_CheckBasePath(t *testing.T) {
	cases := []struct {
		name    string
		base    string
		wantErr bool
	}{
		{name: "none", base: ""},
		{name: "one element", base: "/amer"},
		{name: "two elements", base: "/tools/amer"},
		{name: "digits and hyphen", base: "/a-1"},
		{name: "trailing slash", base: "/amer/", wantErr: true},
		{name: "upper case", base: "/Amer", wantErr: true},
		{name: "reserved admin", base: "/admin/", wantErr: true},
		{name: "empty element", base: "//a", wantErr: true},
		{name: "no leading slash", base: "amer", wantErr: true},
		{name: "root", base: "/", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := CheckBasePath(c.base)

			if c.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func Test_server_prefixedRoutes(t *testing.T) {
	cases := []struct {
		name         string
		target       string
		wantStatus   int
		wantLocation string
		wantBody     string
	}{
		{name: "version", target: testBase + "/api/version", wantStatus: http.StatusOK},
		{name: "table", target: testBase + "/api/table/items", wantStatus: http.StatusOK},
		{name: "prefix alone", target: testBase, wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "prefix with a slash", target: testBase + "/", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "unknown path", target: testBase + "/nothing", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "api alone", target: testBase + "/api", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "table of the api without its element", target: testBase + "/api/t/items", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
		{name: "admin without a slash", target: testBase + "/admin", wantStatus: http.StatusTemporaryRedirect, wantLocation: testBase + "/admin/"},
		{name: "a path under the prefix is not a project route", target: testBase + "/_/", wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "doubled slash", target: testBase + "//api/version?q=1", wantStatus: http.StatusTemporaryRedirect, wantLocation: testBase + "/api/version?q=1"},
		{name: "escaped prefix", target: "/%74ools/amer/api/version", wantStatus: http.StatusNotFound, wantBody: frontNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{BasePath: testBase, Front: setupFront(), Admin: setupAdmin(), Records: &fakeRecords{}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantLocation, rec.Header().Get("Location"))
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_prefixedOutside(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{name: "version goes to the front", target: "/api/version", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "table goes to the front", target: "/api/table/items", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "websocket goes to the front", target: "/ws", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "admin outside the prefix goes to the front", target: "/admin/", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "an unreserved address goes to the front", target: "/_/", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "a sibling of the prefix goes to the front", target: "/tools/amerx/api/version", wantStatus: http.StatusOK, wantBody: frontIndex},
		{name: "a function with an address outside", target: "/api/orders", wantStatus: http.StatusOK, wantBody: "orders"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			functions := setupOrders()
			handler, _ := setupAPI(t, Config{BasePath: testBase, Front: setupFront(), Admin: setupAdmin(),
				Functions: functions, Schema: setupPublic(functions)})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantBody, strings.TrimSpace(rec.Body.String()))
		})
	}
}

func Test_server_prefixedGuards(t *testing.T) {
	crossSite := map[string]string{"Sec-Fetch-Site": "cross-site"}
	cases := []struct {
		name     string
		method   string
		target   string
		host     string
		headers  map[string]string
		wantBody string
	}{
		{name: "host refused under the prefix", method: http.MethodGet, target: testBase + "/api/version", host: "evil.example",
			wantBody: `{"code":"host_refused"}`},
		{name: "host refused outside", method: http.MethodGet, target: "/api/orders", host: "evil.example",
			wantBody: `{"code":"host_refused"}`},
		{name: "cross-site write under the prefix", method: http.MethodPost, target: testBase + "/api/table/items", headers: crossSite,
			wantBody: `{"code":"origin_refused"}`},
		{name: "cross-site write outside", method: http.MethodPost, target: "/api/orders", headers: crossSite,
			wantBody: `{"code":"origin_refused"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			functions := setupOrders()
			handler, _ := setupAPI(t, Config{BasePath: testBase, GuardHost: true, Functions: functions, Schema: setupPublic(functions)})
			req := setupRequest(t, c.method, c.target, "", c.headers)
			if c.host != "" {
				req.Host = c.host
			}

			rec := serve(handler, req)

			assert.Equal(t, http.StatusForbidden, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_prefixedHeaders(t *testing.T) {
	cases := []struct {
		name   string
		target string
	}{
		{name: "under the prefix", target: testBase + "/api/version"},
		{name: "outside", target: "/robots.txt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{BasePath: testBase, Front: setupFront()})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			assert.Equal(t, "same-origin", rec.Header().Get("Referrer-Policy"))
			assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
		})
	}
}

func Test_server_prefixedLimit(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
	}{
		{name: "a route under the prefix", target: testBase + "/api/version", wantStatus: http.StatusTooManyRequests},
		{name: "a function outside", target: "/hello", wantStatus: http.StatusTooManyRequests},
		{name: "a file of the front outside is not counted", target: "/robots.txt", wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupPrefixedLimit(t)

			rec := serve(handler, requestFrom(t, http.MethodGet, c.target, limitAddress))

			assert.Equal(t, c.wantStatus, rec.Code)
		})
	}
}

func Test_server_prefixedDeprecation(t *testing.T) {
	deprecatedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	versions := []schema.Version{
		{Name: "v1", VersionContent: schema.VersionContent{On: true, DeprecatedAt: &deprecatedAt, Tables: setupServedTables()}},
		{Name: "v2", VersionContent: schema.VersionContent{On: true, Tables: setupServedTables()}},
	}
	want := "@" + strconv.FormatInt(deprecatedAt.Unix(), 10)
	cases := []struct {
		name       string
		target     string
		wantHeader string
	}{
		{name: "deprecated version under the prefix", target: testBase + "/api/v1/table/items", wantHeader: want},
		{name: "version not deprecated under the prefix", target: testBase + "/api/v2/table/items"},
		{name: "deprecated version outside the prefix", target: "/api/v1/table/items"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{BasePath: testBase,
				Schema: versionedSchema{fakeSchema: &fakeSchema{}, last: 2, versions: versions}, Records: &fakeRecords{}, Versions: &fakeVersions{}})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantHeader, rec.Header().Get("Deprecation"))
		})
	}
}

func Test_server_prefixedAdmin(t *testing.T) {
	cases := []struct {
		name     string
		base     string
		target   string
		wantBody string
	}{
		{name: "index under the prefix", base: testBase, target: testBase + "/admin/",
			wantBody: `<script src="/tools/amer/admin/assets/a.js"></script>`},
		{name: "page of the router under the prefix", base: testBase, target: testBase + "/admin/tables/items",
			wantBody: `<script src="/tools/amer/admin/assets/a.js"></script>`},
		{name: "another file is untouched", base: testBase, target: testBase + "/admin/assets/a.js",
			wantBody: `console.log("./x")`},
		{name: "index without a prefix", target: "/admin/", wantBody: `<script src="/admin/assets/a.js"></script>`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{BasePath: c.base, Admin: setupAddressedAdmin()})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.wantBody, strings.TrimSpace(rec.Body.String()))
		})
	}
}

func Test_server_adminAppHome(t *testing.T) {
	cases := []struct {
		path string
		meta string
	}{
		{path: "", meta: `<meta name="amer-app-home" content="">`},
		{path: "/", meta: `<meta name="amer-app-home" content="/">`},
		{path: `/app/"x"&/`, meta: `<meta name="amer-app-home" content="/app/&#34;x&#34;&amp;/">`},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			admin := fstest.MapFS{"index.html": {Data: []byte(`<meta name="amer-app-home" content="">`)}}
			handler, _ := setupAPI(t, Config{BasePath: testBase, AppHomePath: c.path, Admin: admin})

			rec := serve(handler, setupRequest(t, http.MethodGet, testBase+"/admin/tables/items", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, c.meta, rec.Body.String())
		})
	}
}

func Test_server_prefixedOpenAPI(t *testing.T) {
	functions := map[string]Function{
		"open": {Serve: answerNothing},
		"at":   {Serve: answerNothing, Address: gen.Address{Method: http.MethodGet, Path: "/orders/{id}"}},
	}
	handler, _ := setupAPI(t, Config{BasePath: testBase, Schema: setupPublic(functions), Functions: functions})

	rec := serve(handler, setupRequest(t, http.MethodGet, testBase+"/api/openapi.json", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	var document struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &document))
	assert.Contains(t, document.Paths, testBase+"/api/table/items")
	assert.Contains(t, document.Paths, testBase+"/api/batch")
	assert.Contains(t, document.Paths, testBase+"/api/rpc/open")
	assert.Contains(t, document.Paths, "/orders/{id}")
	assert.NotContains(t, document.Paths, testBase+"/orders/{id}")
}

func Test_server_prefixedSchema(t *testing.T) {
	functions := map[string]Function{
		"open": {Serve: answerNothing},
		"at":   {Serve: answerNothing, Address: gen.Address{Method: http.MethodGet, Path: "/orders/{id}"}},
	}
	fake := &fakeSchema{described: store.Description{Functions: map[string]schema.FunctionAccess{
		"open": {Public: true}, "at": {Public: true}}}}
	handler, _ := setupAPI(t, Config{BasePath: testBase, Schema: fake, Functions: functions})

	rec := serve(handler, setupRequest(t, http.MethodGet, testBase+"/api/schema", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	var description struct {
		Functions map[string]struct {
			Path string `json:"path"`
		} `json:"functions"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &description))
	assert.Equal(t, testBase+"/api/rpc/open", description.Functions["open"].Path)
	assert.Equal(t, "/orders/{id}", description.Functions["at"].Path)
}

func Test_server_withoutPrefix(t *testing.T) {
	handler, _ := setupAPI(t, Config{})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/api/t/items", "", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, frontNotFound, rec.Body.String())
}
