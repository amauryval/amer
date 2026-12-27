package amer_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func Test_App_Records(t *testing.T) {
	options := setupOptions(t)
	options.Migrations.(fstest.MapFS)["0002_open.sql"] = &fstest.MapFile{
		Data: []byte(`/* amer {"tables":{"items":{"api":true,"public":{"fields":["title"],"where":{"title":"a"}}}}} */`),
	}
	app, logs := setupApp(t, options)
	setupItemFunctions(app)
	base, _ := startApp(t, app, logs)
	admin := setupAdmin(t, base)
	for _, title := range []string{"a", "b"} {
		status, _ := call(t, admin, http.MethodPost, base+"/api/rpc/add", "", title)
		assert.Equal(t, http.StatusOK, status)
	}
	cases := []struct {
		name       string
		client     *http.Client
		query      string
		wantStatus int
		wantB      bool
		wantHidden bool
	}{
		{name: "the administrator reads everything", client: admin, wantStatus: http.StatusOK, wantB: true, wantHidden: true},
		{name: "the administrator reads as a visitor", client: admin, query: "?as=visitor", wantStatus: http.StatusOK},
		{name: "a visitor reads what is open", client: setupBrowser(t), wantStatus: http.StatusOK},
		{name: "a visitor is not the administrator", client: setupBrowser(t), query: "?as=admin", wantStatus: http.StatusUnauthorized},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp, body := send(t, c.client, http.MethodGet, base+"/api/t/items"+c.query)

			assert.Equal(t, c.wantStatus, resp.StatusCode)
			assert.Equal(t, c.wantStatus == http.StatusOK, strings.Contains(body, `"title":"a"`))
			assert.Equal(t, c.wantB, strings.Contains(body, `"title":"b"`))
			assert.Equal(t, c.wantHidden, strings.Contains(body, `"created_at"`))
		})
	}
}

func Test_App_Records_writes(t *testing.T) {
	app, logs := setupApp(t, setupOptions(t))
	base, _ := startApp(t, app, logs)
	admin := setupAdmin(t, base)

	status, body := call(t, admin, http.MethodPost, base+"/api/t/items", "", `{"title":"a"}`)
	require.Equal(t, http.StatusCreated, status)
	var created struct{ Item amer.Record }
	require.NoError(t, json.Unmarshal([]byte(body), &created))
	record := base + "/api/t/items/" + created.Item["id"].(string)

	status, _ = call(t, setupBrowser(t), http.MethodPatch, record, "", `{"title":"x","_version":1}`)
	assert.Equal(t, http.StatusUnauthorized, status)
	status, body = call(t, admin, http.MethodPatch, record, "", `{"title":"b","_version":1}`)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"b"`)
	status, body = call(t, admin, http.MethodPatch, record, "", `{"title":"c","_version":1}`)
	assert.Equal(t, http.StatusConflict, status)
	assert.Contains(t, body, `"title":"b"`)

	status, body = call(t, admin, http.MethodPost, base+"/api/batch", "",
		`{"writes":[{"op":"create","table":"items","values":{"title":"d"}},{"op":"create","table":"items","values":{"title":"b"}}]}`)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, body, `"writes[1].title"`)
	_, body = send(t, admin, http.MethodGet, base+"/api/t/items")
	assert.NotContains(t, body, `"title":"d"`)

	status, _ = call(t, admin, http.MethodDelete, record+"?_version=2", "", "")
	assert.Equal(t, http.StatusNoContent, status)
	status, _ = call(t, admin, http.MethodGet, record, "", "")
	assert.Equal(t, http.StatusNotFound, status)
}

func Test_App_Schema(t *testing.T) {
	options := setupOptions(t)
	options.Migrations = nil
	options.MigrationsDir = filepath.Join(t.TempDir(), "migrations")
	app, logs := setupApp(t, options)
	base, _ := startApp(t, app, logs)
	admin := setupAdmin(t, base)
	table := base + "/api/schema/tables/notes"
	definition := `{"version":0,"fields":[{"name":"title","type":"text","required":true}],"api":true,"public":{"fields":["title"],"where":{}}}`

	status, body := call(t, admin, http.MethodPut, table+"?dry_run=true", "", definition)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "CREATE TABLE")
	status, _ = call(t, admin, http.MethodGet, base+"/api/t/notes", "", "")
	assert.Equal(t, http.StatusNotFound, status)

	status, body = call(t, admin, http.MethodPut, table, "", definition)
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"version":1}`, body)
	status, _ = call(t, admin, http.MethodPost, base+"/api/t/notes", "", `{"title":"a"}`)
	assert.Equal(t, http.StatusCreated, status)
	status, body = call(t, setupBrowser(t), http.MethodGet, base+"/api/t/notes", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"a"`)

	status, body = call(t, admin, http.MethodPut, table, "", definition)
	assert.Equal(t, http.StatusConflict, status)
	assert.JSONEq(t, `{"code":"conflict","params":{"version":1}}`, body)
	status, body = call(t, admin, http.MethodGet, base+"/api/schema/migrations/1", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "CREATE TABLE")
	status, _ = call(t, admin, http.MethodDelete, table+"?version=1", "", "")
	assert.Equal(t, http.StatusOK, status)
	status, _ = call(t, setupBrowser(t), http.MethodGet, base+"/api/t/notes", "", "")
	assert.Equal(t, http.StatusNotFound, status)
}
