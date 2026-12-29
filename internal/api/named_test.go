package api

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/limits"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type namedSchema struct {
	*fakeSchema
	apis   map[string][]schema.Version
	tables map[string]*schema.Table
}

func (s namedSchema) Current() (*schema.Schema, int) {
	return &schema.Schema{APIs: s.apis, Tables: s.tables}, 7
}

type namedSetup struct {
	base     string
	caller   auth.Caller
	records  Records
	writes   Writes
	versions *fakeVersions
	apis     map[string][]schema.Version
	tables   map[string]*schema.Table
	front    fs.FS
	limits   *limits.Guard
}

func setupShopVersions(allows []string) []schema.Version {
	return []schema.Version{{Name: "v2", VersionContent: schema.VersionContent{On: true,
		Tables: []schema.VersionTable{{Name: "things", Table: "things", Allows: allows,
			Fields: []schema.VersionField{{Name: "name", Field: "name"}}}}}}}
}

func setupShop(caller auth.Caller) namedSetup {
	return namedSetup{caller: caller, records: &fakeRecords{}, writes: &fakeWrites{}, versions: &fakeVersions{},
		apis:   map[string][]schema.Version{"shop": setupShopVersions(schema.Operations())},
		tables: map[string]*schema.Table{"things": {Name: "things", API: true}}}
}

func (n namedSetup) handler(t *testing.T) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{BasePath: n.base, SignIn: &fakeSignIn{caller: n.caller},
		Schema:  namedSchema{fakeSchema: &fakeSchema{}, apis: n.apis, tables: n.tables},
		Records: n.records, Writes: n.writes, Versions: n.versions, Front: n.front, Limits: n.limits})
	return handler
}

func Test_server_named_routes(t *testing.T) {
	const list = `{"items":[],"next":null}`
	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		caller     auth.Caller
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "the records of a table", method: http.MethodGet, path: "/shop/api/table/things", caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: list},
		{name: "a record of a table", method: http.MethodGet, path: "/shop/api/table/things/x", caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"x"}}`},
		{name: "the records of a table, as a visitor", method: http.MethodGet, path: "/shop/api/table/things",
			caller: callerVisitor, wantStatus: http.StatusOK, wantBody: list},
		{name: "a record created", method: http.MethodPost, path: "/shop/api/table/things", body: `{"name":"x"}`,
			caller: callerAdmin, wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`},
		{name: "a batch written", method: http.MethodPost, path: "/shop/api/batch",
			body:   `{"writes":[{"op":"create","table":"things","values":{"name":"x"}}]}`,
			caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"items":[{"id":"a"}]}`},
		{name: "the description", method: http.MethodGet, path: "/shop/api/openapi.json", caller: callerAdmin,
			wantStatus: http.StatusOK},
		{name: "a version of it", method: http.MethodGet, path: "/shop/api/v2/table/things", caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: list},
		{name: "real time", method: http.MethodGet, path: "/shop/ws", caller: callerAdmin, wantStatus: http.StatusOK},
		{name: "a table it does not serve", method: http.MethodGet, path: "/shop/api/table/secret", caller: callerAdmin,
			err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "the API root", method: http.MethodGet, path: "/shop/api", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "the files of the project", method: http.MethodGet, path: "/shop/api/files", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "the version of the binary", method: http.MethodGet, path: "/shop/api/version", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a function", method: http.MethodPost, path: "/shop/api/rpc/x", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a version not served", method: http.MethodGet, path: "/shop/api/v9/table/things", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, base := range []string{"", "/x"} {
		for _, c := range cases {
			t.Run(base+" "+c.name, func(t *testing.T) {
				n := setupShop(c.caller)
				n.base, n.records = base, &fakeRecords{err: c.err}

				rec := serve(n.handler(t), setupRequest(t, c.method, base+c.path, c.body, nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				if c.wantBody != "" {
					assert.JSONEq(t, c.wantBody, rec.Body.String())
				}
			})
		}
	}
}

func Test_server_named_redirect(t *testing.T) {
	for _, base := range []string{"", "/x"} {
		t.Run("a double slash under "+base, func(t *testing.T) {
			n := setupShop(callerAdmin)
			n.base = base

			rec := serve(n.handler(t), setupRequest(t, http.MethodGet, base+"/shop/api//table/things", "", nil))

			assert.Equal(t, http.StatusTemporaryRedirect, rec.Code)
			assert.Equal(t, base+"/shop/api/table/things", rec.Header().Get("Location"))
		})
	}
}

func Test_server_named_front(t *testing.T) {
	front := fstest.MapFS{"index.html": {Data: []byte("<html>front</html>")}}
	cases := []struct {
		name       string
		base       string
		target     string
		wantStatus int
	}{
		{name: "the front of a path of the project", target: "/shop", wantStatus: http.StatusOK},
		{name: "a page of the project", target: "/shop/other", wantStatus: http.StatusOK},
		{name: "under a prefix the front is not", base: "/x", target: "/x/shop", wantStatus: http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := setupShop(callerAdmin)
			n.base, n.front = c.base, front

			rec := serve(n.handler(t), setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
		})
	}
}

func Test_server_named_deprecation(t *testing.T) {
	deprecatedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name       string
		target     string
		wantHeader bool
	}{
		{name: "a deprecated version of it", target: "/shop/api/v1/table/things", wantHeader: true},
		{name: "its current version", target: "/shop/api/table/things"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := setupShop(callerAdmin)
			n.apis = map[string][]schema.Version{"shop": {
				{Name: "v1", VersionContent: schema.VersionContent{On: true, DeprecatedAt: &deprecatedAt,
					Tables: setupShopVersions(nil)[0].Tables}},
				setupShopVersions(schema.Operations())[0],
			}}

			rec := serve(n.handler(t), setupRequest(t, http.MethodGet, c.target, "", nil))

			want := ""
			if c.wantHeader {
				want = "@" + strconv.FormatInt(deprecatedAt.Unix(), 10)
			}
			assert.Equal(t, want, rec.Header().Get("Deprecation"))
		})
	}
}

func Test_server_named_rate(t *testing.T) {
	n := setupShop(callerAdmin)
	n.limits = limits.NewGuard(limits.Config{Rate: func() int { return 1 },
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	handler := n.handler(t)

	first := serve(handler, setupRequest(t, http.MethodGet, "/shop/api/table/things", "", nil))
	second := serve(handler, setupRequest(t, http.MethodGet, "/shop/api/table/things", "", nil))

	assert.Equal(t, http.StatusOK, first.Code)
	assert.Equal(t, http.StatusTooManyRequests, second.Code)
}

func Test_server_named_origin(t *testing.T) {
	n := setupShop(callerAdmin)

	rec := serve(n.handler(t), setupRequest(t, http.MethodPost, "/shop/api/table/things", `{"name":"x"}`,
		map[string]string{"Sec-Fetch-Site": "cross-site"}))

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func Test_server_named_use(t *testing.T) {
	n := setupShop(callerAdmin)

	serve(n.handler(t), setupRequest(t, http.MethodGet, "/shop/api/table/things", "", nil))

	assert.Equal(t, []string{"shop/v2"}, n.versions.used)
}
