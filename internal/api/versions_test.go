package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type fakeVersions struct {
	used    []string
	created store.SchemaChange
	retired store.SchemaChange
}

func (v *fakeVersions) ListAPIs(context.Context) (store.APIList, error) {
	return store.APIList{}, nil
}

func (v *fakeVersions) CreateVersion(_ context.Context, change store.SchemaChange) (string, int, error) {
	v.created = change
	return "v1", 2, nil
}

func (v *fakeVersions) RetireVersions(_ context.Context, change store.SchemaChange) ([]string, int, error) {
	v.retired = change
	return []string{"v1"}, 2, nil
}

func (v *fakeVersions) UsedVersion(api, name string) {
	v.used = append(v.used, schema.QualifiedName(api, name))
}

type versionedSchema struct {
	*fakeSchema
	last     int
	versions []schema.Version
}

func (s versionedSchema) Current() (*schema.Schema, int) {
	return &schema.Schema{LastVersion: s.last, Versions: s.versions}, 7
}

func setupServedTables() []schema.VersionTable {
	return []schema.VersionTable{{Name: "a", Table: "things", Fields: []schema.VersionField{{Name: "title", Field: "heading"}}}}
}

func setupServedVersions() []schema.Version {
	return []schema.Version{{Name: "v1", VersionContent: schema.VersionContent{On: true, Tables: setupServedTables()}},
		{Name: "v2", VersionContent: schema.VersionContent{Tables: setupServedTables()}}}
}

func setupVersioned(t *testing.T, caller auth.Caller, records *fakeRecords, writes *fakeWrites,
	versions *fakeVersions,
) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: caller}, Schema: versionedSchema{fakeSchema: &fakeSchema{}, last: 2, versions: setupServedVersions()},
		Records: records, Writes: writes, Versions: versions})
	return handler
}

func setupSchemaAPI(t *testing.T, caller auth.Caller, sch *fakeSchema) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: caller}, Schema: sch, Versions: &fakeVersions{}})
	return handler
}

func Test_server_versions_routes(t *testing.T) {
	const (
		unauthenticated = `{"code":"unauthenticated"}`
		forbidden       = `{"code":"forbidden"}`
		notFound        = `{"code":"not_found"}`
	)
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		caller     auth.Caller
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "a version replaced", method: http.MethodPut, target: "/api/apis/main/versions/v1",
			body: `{"version":1,"on":true,"deprecated":false,"tables":[]}`, caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"version":2}`},
		{name: "a version replaced without on", method: http.MethodPut, target: "/api/apis/main/versions/v1",
			body: `{"version":1,"deprecated":false,"tables":[]}`, caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"on","code":"required"}]}}`},
		{name: "a version replaced without tables", method: http.MethodPut, target: "/api/apis/main/versions/v1",
			body: `{"version":1,"on":true,"deprecated":false}`, caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"tables","code":"required"}]}}`},
		{name: "a version replaced with an unknown key", method: http.MethodPut, target: "/api/apis/main/versions/v1",
			body: `{"version":1,"on":true,"deprecated":false,"tables":[],"z":1}`, caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"z","code":"unknown"}]}}`},
		{name: "a version replaced that does not exist", method: http.MethodPut, target: "/api/apis/main/versions/v9",
			body: `{"version":1,"on":true,"deprecated":false,"tables":[]}`, caller: callerAdmin, err: store.ErrNotFound,
			wantStatus: http.StatusNotFound, wantBody: notFound},
		{name: "a visitor replaces a version", method: http.MethodPut, target: "/api/apis/main/versions/v1",
			body: `{"version":1,"on":true,"deprecated":false,"tables":[]}`, caller: callerVisitor, wantStatus: http.StatusUnauthorized,
			wantBody: unauthenticated},
		{name: "a user who is not an administrator replaces a version", method: http.MethodPut,
			target: "/api/apis/main/versions/v1", body: `{"version":1,"on":true,"deprecated":false,"tables":[]}`, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: forbidden},
		{name: "a version replaced without deprecated", method: http.MethodPut, target: "/api/apis/main/versions/v1",
			body: `{"version":1,"on":true,"tables":[]}`, caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"deprecated","code":"required"}]}}`},
		{name: "a version replaced with a deprecation that is not a flag", method: http.MethodPut,
			target: "/api/apis/main/versions/v1", body: `{"version":1,"on":true,"deprecated":1,"tables":[]}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"deprecated","code":"type","params":{"type":"boolean"}}]}}`},
		{name: "a version replaced with a deprecation time", method: http.MethodPut, target: "/api/apis/main/versions/v1",
			body:   `{"version":1,"on":true,"deprecated":false,"deprecated_at":"2026-01-01T00:00:00Z","tables":[]}`,
			caller: callerAdmin, wantStatus: http.StatusBadRequest,
			wantBody: `{"code":"invalid","params":{"problems":[{"path":"deprecated_at","code":"unknown"}]}}`},
		{name: "a version deleted", method: http.MethodDelete, target: "/api/apis/main/versions/v1?version=1",
			caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"version":2}`},
		{name: "a version deleted that does not exist", method: http.MethodDelete, target: "/api/apis/main/versions/v9?version=1",
			caller: callerAdmin, err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: notFound},
		{name: "a visitor deletes a version", method: http.MethodDelete, target: "/api/apis/main/versions/v1?version=1",
			caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: unauthenticated},
		{name: "a user who is not an administrator deletes a version", method: http.MethodDelete,
			target: "/api/apis/main/versions/v1?version=1", caller: callerStranger, wantStatus: http.StatusForbidden,
			wantBody: forbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupSchemaAPI(t, c.caller, &fakeSchema{err: c.err})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_versions_change(t *testing.T) {
	sch := &fakeSchema{}
	handler := setupSchemaAPI(t, callerAdmin, sch)

	serve(handler, setupRequest(t, http.MethodPut, "/api/apis/main/versions/v1",
		`{"version":1,"on":true,"deprecated":false,"tables":[{"name":"a","table":"things","allows":["read","create","update","delete"],"fields":[{"name":"title","field":"heading"}]}]}`, nil))

	require.NotNil(t, sch.changed)
	assert.Equal(t, 1, sch.changed.Version)
	assert.Equal(t, "v1", sch.changed.API.Name)
	assert.Equal(t, &schema.VersionContent{On: true, Tables: []schema.VersionTable{{Name: "a", Table: "things",
		Allows: schema.Operations(), Fields: []schema.VersionField{{Name: "title", Field: "heading"}}}}}, sch.changed.API.Put)

	serve(handler, setupRequest(t, http.MethodDelete, "/api/apis/main/versions/v1?version=3", "", nil))

	require.NotNil(t, sch.changed)
	assert.Equal(t, 3, sch.changed.Version)
	assert.Equal(t, "v1", sch.changed.API.Name)
	assert.True(t, sch.changed.API.Drop)
}

func Test_server_schema_served(t *testing.T) {
	cases := []struct {
		name     string
		method   string
		target   string
		body     string
		err      error
		wantBody string
	}{
		{name: "a field served refuses the put", method: http.MethodPut, target: "/api/schema/tables/things",
			body:     `{"version":1,"fields":[{"name":"heading","type":"text"}]}`,
			err:      &schema.ServedError{Table: "things", Field: "heading", Versions: []string{"v1"}},
			wantBody: `{"code":"served","params":{"table":"things","field":"heading","versions":["v1"]}}`},
		{name: "a table served refuses the drop", method: http.MethodDelete, target: "/api/schema/tables/things?version=1",
			err:      &schema.ServedError{Table: "things", Versions: []string{"v1"}},
			wantBody: `{"code":"served","params":{"table":"things","versions":["v1"]}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupSchemaAPI(t, callerAdmin, &fakeSchema{err: c.err})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, http.StatusConflict, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_versioned_reads(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "the records of a version", method: http.MethodGet, target: "/api/v1/table/a", caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: `{"items":[],"next":null}`},
		{name: "a record of a version", method: http.MethodGet, target: "/api/v1/table/a/x", caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: `{"item":{"id":"x"}}`},
		{name: "the records of a version, as a visitor", method: http.MethodGet, target: "/api/v1/table/a",
			caller: callerVisitor, wantStatus: http.StatusOK, wantBody: `{"items":[],"next":null}`},
		{name: "the current version answers as the unversioned records", method: http.MethodGet,
			target: "/api/v3/table/things", caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"items":[],"next":null}`},
		{name: "the version after the current one", method: http.MethodGet, target: "/api/v4/table/a", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a version switched off", method: http.MethodGet, target: "/api/v2/table/a", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a version not served", method: http.MethodGet, target: "/api/v9/table/a", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a method not allowed", method: http.MethodPut, target: "/api/v1/table/a", caller: callerAdmin,
			wantStatus: http.StatusMethodNotAllowed, wantBody: `{"code":"method_not_allowed"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupVersioned(t, c.caller, &fakeRecords{}, &fakeWrites{}, &fakeVersions{})

			rec := serve(handler, setupRequest(t, c.method, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_versioned_head(t *testing.T) {
	handler := setupVersioned(t, callerAdmin, &fakeRecords{}, &fakeWrites{}, &fakeVersions{})

	rec := serve(handler, setupRequest(t, http.MethodHead, "/api/v1/table/a", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
}

func Test_server_versioned_writes(t *testing.T) {
	const (
		batch = `{"writes":[{"op":"create","table":"a","values":{"title":"x"}},` +
			`{"op":"create","table":"a","values":{"title":"y"}}]}`
	)
	batchWrites := []store.Write{
		{Op: store.Create, Table: "things", Values: store.Record{"heading": "x"}},
		{Op: store.Create, Table: "things", Values: store.Record{"heading": "y"}},
	}
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		caller     auth.Caller
		err        error
		wantStatus int
		wantBody   string
		wantWrites []store.Write
	}{
		{name: "a record created", method: http.MethodPost, target: "/api/v1/table/a", body: `{"title":"x"}`,
			caller: callerAdmin, wantStatus: http.StatusCreated, wantBody: `{"item":{"id":"a"}}`,
			wantWrites: []store.Write{{Op: store.Create, Table: "things", Values: store.Record{"heading": "x"}}}},
		{name: "a record updated", method: http.MethodPatch, target: "/api/v1/table/a/n",
			body: `{"_version":1,"title":"y"}`, caller: callerAdmin, wantStatus: http.StatusOK,
			wantBody: `{"item":{"id":"a"}}`,
			wantWrites: []store.Write{{Op: store.Update, Table: "things", ID: "n", Version: 1,
				Values: store.Record{"heading": "y"}}}},
		{name: "a record deleted", method: http.MethodDelete, target: "/api/v1/table/a/n?_version=1",
			caller: callerAdmin, wantStatus: http.StatusNoContent,
			wantWrites: []store.Write{{Op: store.Delete, Table: "things", ID: "n", Version: 1}}},
		{name: "a batch written", method: http.MethodPost, target: "/api/v1/batch", body: batch,
			caller: callerAdmin, wantStatus: http.StatusOK, wantBody: `{"items":[{"id":"a"},{"id":"a"}]}`,
			wantWrites: batchWrites},
		{name: "a batch refused on a field", method: http.MethodPost, target: "/api/v1/batch", body: batch,
			caller: callerAdmin, err: &store.WriteError{Index: 1, Err: &store.InvalidError{
				Problems: []schema.Problem{{Path: "heading", Code: schema.CodeRequired}}}},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"writes[1].title","code":"required"}]}}`,
			wantWrites: batchWrites},
		{name: "a batch refused on a table", method: http.MethodPost, target: "/api/v1/batch", body: batch,
			caller: callerAdmin, err: &store.WriteError{Index: 0, Err: store.ErrNoTable},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"writes[0].table","code":"unknown"}]}}`,
			wantWrites: batchWrites},
		{name: "a visitor creates a record", method: http.MethodPost, target: "/api/v1/table/a", body: `{"title":"x"}`,
			caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			writes := &fakeWrites{err: c.err}
			handler := setupVersioned(t, c.caller, &fakeRecords{}, writes, &fakeVersions{})

			rec := serve(handler, setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
			assert.Equal(t, c.wantWrites, writes.writes)
		})
	}
}

func Test_server_versioned_use(t *testing.T) {
	cases := []struct {
		name     string
		target   string
		wantUsed []string
	}{
		{name: "a version served is used", target: "/api/v1/table/a", wantUsed: []string{"v1"}},
		{name: "a version switched off is not used", target: "/api/v2/table/a"},
		{name: "a version not served is not used", target: "/api/v9/table/a"},
		{name: "the unversioned records are not a version", target: "/api/table/a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			versions := &fakeVersions{}
			handler := setupVersioned(t, callerAdmin, &fakeRecords{}, &fakeWrites{}, versions)

			serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantUsed, versions.used)
		})
	}
}

func Test_server_versioned_openapi(t *testing.T) {
	cases := []struct {
		name       string
		caller     auth.Caller
		target     string
		wantStatus int
	}{
		{name: "the description of a version", caller: callerAdmin, target: "/api/v1/openapi.json",
			wantStatus: http.StatusOK},
		{name: "a visitor", caller: callerVisitor, target: "/api/v1/openapi.json", wantStatus: http.StatusUnauthorized},
		{name: "a user who is not an administrator", caller: callerStranger, target: "/api/v1/openapi.json",
			wantStatus: http.StatusForbidden},
		{name: "a version switched off", caller: callerAdmin, target: "/api/v2/openapi.json",
			wantStatus: http.StatusNotFound},
		{name: "a version not served", caller: callerAdmin, target: "/api/v9/openapi.json",
			wantStatus: http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupVersioned(t, c.caller, &fakeRecords{}, &fakeWrites{}, &fakeVersions{})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
		})
	}
}

func Test_server_versions_create(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "a version frozen", body: `{"version":1}`, caller: callerAdmin, wantStatus: http.StatusCreated,
			wantBody: `{"name":"v1","current":"v2","version":2}`},
		{name: "a version frozen with from", body: `{"version":1,"from":"v1"}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"from","code":"unknown"}]}}`},
		{name: "a visitor freezes a version", body: `{"version":1}`, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{SignIn: &fakeSignIn{caller: c.caller}, Schema: &fakeSchema{},
				Versions: &fakeVersions{}})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/apis/main/versions", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}

func Test_server_unversioned(t *testing.T) {
	cases := []struct {
		name       string
		target     string
		caller     auth.Caller
		wantStatus int
	}{
		{name: "the version of the binary", target: "/api/version", caller: callerVisitor, wantStatus: http.StatusOK},
		{name: "the former versions path", target: "/api/versions", caller: callerAdmin, wantStatus: http.StatusNotFound},
		{name: "the records of the tables", target: "/api/table/a", caller: callerAdmin, wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupVersioned(t, c.caller, &fakeRecords{}, &fakeWrites{}, &fakeVersions{})

			rec := serve(handler, setupRequest(t, http.MethodGet, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
		})
	}
}
