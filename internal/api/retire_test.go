package api

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func Test_server_retire(t *testing.T) {
	const (
		unauthenticated = `{"code":"unauthenticated"}`
		forbidden       = `{"code":"forbidden"}`
	)
	cases := []struct {
		name       string
		method     string
		body       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
		wantRetire *schema.Retirement
	}{
		{name: "the former versions deprecated", method: http.MethodPost,
			body: `{"version":1,"keep":"v2","how":"deprecate"}`, caller: callerAdmin, wantStatus: http.StatusOK,
			wantBody: `{"version":2,"versions":["v1"]}`, wantRetire: &schema.Retirement{Keep: "v2"}},
		{name: "the former versions deleted", method: http.MethodPost,
			body: `{"version":1,"keep":"v2","how":"delete"}`, caller: callerAdmin, wantStatus: http.StatusOK,
			wantBody: `{"version":2,"versions":["v1"]}`, wantRetire: &schema.Retirement{Keep: "v2", Delete: true}},
		{name: "how unknown", method: http.MethodPost,
			body: `{"version":1,"keep":"v2","how":"x"}`, caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"how","code":"values","params":{"values":["deprecate","delete"]}}]}}`},
		{name: "keep and how missing", method: http.MethodPost, body: `{"version":1}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"keep","code":"required"},{"path":"how","code":"required"}]}}`},
		{name: "a visitor retires", method: http.MethodPost, body: `{"version":1,"keep":"v2","how":"deprecate"}`,
			caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "a user who is not an administrator retires", method: http.MethodPost,
			body: `{"version":1,"keep":"v2","how":"deprecate"}`, caller: callerStranger, wantStatus: http.StatusForbidden,
			wantBody: forbidden},
		{name: "a retirement read", method: http.MethodGet, caller: callerAdmin, wantStatus: http.StatusMethodNotAllowed,
			wantBody: `{"code":"method_not_allowed"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			versions := &fakeVersions{}
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: c.caller}, Schema: &fakeSchema{},
				Versions: versions})

			rec := serve(handler, setupRequest(t, c.method, "/api/apis/main/versions/retire", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			if c.wantRetire != nil {
				assert.Equal(t, c.wantRetire, versions.retired.API.Retire)
			}
		})
	}
}

func Test_server_deprecation(t *testing.T) {
	deprecatedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	versions := []schema.Version{
		{Name: "v1", VersionContent: schema.VersionContent{On: true, DeprecatedAt: &deprecatedAt,
			Tables: setupServedTables()}},
		{Name: "v2", VersionContent: schema.VersionContent{On: true, Tables: setupServedTables()}},
		{Name: "v3", VersionContent: schema.VersionContent{DeprecatedAt: &deprecatedAt, Tables: setupServedTables()}},
	}
	want := "@" + strconv.FormatInt(deprecatedAt.Unix(), 10)
	cases := []struct {
		name       string
		method     string
		target     string
		err        error
		wantStatus int
		wantHeader bool
	}{
		{name: "a deprecated version answers", method: http.MethodGet, target: "/api/v1/table/a",
			wantStatus: http.StatusOK, wantHeader: true},
		{name: "a table not served by a deprecated version", method: http.MethodGet, target: "/api/v1/table/zzz",
			err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantHeader: true},
		{name: "a route under a deprecated version", method: http.MethodGet, target: "/api/v1/nothing",
			wantStatus: http.StatusNotFound, wantHeader: true},
		{name: "a method refused by a deprecated version", method: http.MethodPut, target: "/api/v1/table/a",
			wantStatus: http.StatusMethodNotAllowed, wantHeader: true},
		{name: "a version not deprecated", method: http.MethodGet, target: "/api/v2/table/a",
			wantStatus: http.StatusOK},
		{name: "a deprecated version switched off", method: http.MethodGet, target: "/api/v3/table/a",
			wantStatus: http.StatusNotFound},
		{name: "the current version", method: http.MethodGet, target: "/api/v4/table/a", wantStatus: http.StatusOK},
		{name: "the unversioned records", method: http.MethodGet, target: "/api/table/a", wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: callerAdmin},
				Schema:  versionedSchema{fakeSchema: &fakeSchema{}, last: 3, versions: versions},
				Records: &fakeRecords{err: c.err}, Writes: &fakeWrites{}, Versions: &fakeVersions{}})

			rec := serve(handler, setupRequest(t, c.method, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantHeader {
				assert.Equal(t, want, rec.Header().Get("Deprecation"))
			} else {
				assert.Empty(t, rec.Header().Get("Deprecation"))
			}
		})
	}
}
