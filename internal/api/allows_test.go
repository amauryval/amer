package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func setupAllowing(allows []string, api bool) namedSetup {
	n := setupShop(callerAdmin)
	n.apis = map[string][]schema.Version{"shop": setupShopVersions(allows)}
	n.tables = map[string]*schema.Table{"things": {Name: "things", API: api}}
	return n
}

func Test_server_allows_methods(t *testing.T) {
	cases := []struct {
		name      string
		method    string
		target    string
		body      string
		wantAllow string
	}{
		{name: "a record patched without update", method: http.MethodPatch, target: "/shop/api/table/things/x",
			body: `{"_version":1,"name":"y"}`, wantAllow: "GET, HEAD"},
		{name: "a record deleted without delete", method: http.MethodDelete, target: "/shop/api/table/things/x?_version=1",
			wantAllow: "GET, HEAD"},
		{name: "a table patched", method: http.MethodPatch, target: "/shop/api/table/things",
			body: `{"name":"y"}`, wantAllow: "GET, HEAD, POST"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := setupAllowing([]string{schema.OpRead, schema.OpCreate}, true)

			rec := serve(n.handler(t), setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
			assert.Equal(t, c.wantAllow, rec.Header().Get("Allow"))
		})
	}
}

func Test_server_allows_batch(t *testing.T) {
	n := setupAllowing([]string{schema.OpRead, schema.OpCreate}, true)
	writes := &fakeWrites{}
	n.writes = writes

	rec := serve(n.handler(t), setupRequest(t, http.MethodPost, "/shop/api/batch",
		`{"writes":[{"op":"create","table":"things","values":{"name":"x"}},`+
			`{"op":"update","table":"things","id":"x","_version":1,"values":{"name":"y"}}]}`, nil))

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Nil(t, writes.writes)
}

func Test_server_allows_reads(t *testing.T) {
	writeOnly := []string{schema.OpCreate, schema.OpUpdate, schema.OpDelete}
	cases := []struct {
		name       string
		method     string
		target     string
		body       string
		allows     []string
		api        bool
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "a list without read", method: http.MethodGet, target: "/shop/api/table/things", allows: writeOnly,
			api: true, err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "an item without read", method: http.MethodGet, target: "/shop/api/table/things/x", allows: writeOnly,
			api: true, err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a record created without read", method: http.MethodPost, target: "/shop/api/table/things",
			body: `{"name":"x"}`, allows: writeOnly, api: true, wantStatus: http.StatusCreated,
			wantBody: `{"item":{"id":"a"}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := setupAllowing(c.allows, c.api)
			n.records = &fakeRecords{err: c.err}

			rec := serve(n.handler(t), setupRequest(t, c.method, c.target, c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
		})
	}
}
