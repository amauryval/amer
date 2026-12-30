//go:build authdemo

package amer_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

const dataCSV = "code,n\n01234,1\n02000,2\n"

func setupDataFilesApp(t *testing.T) (string, func() error) {
	t.Helper()
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	setupChanges(t, options, setupPut(t, "items",
		`{"fields":[{"name":"title","type":"text"},{"name":"cover","type":"file"}],"api":true,`+
			`"roles":{"editor":"write"},`+
			`"public":{"fields":["title","cover"],"where":{"title":"open"}}}`))
	app, logs := setupApp(t, options)
	return startApp(t, app, logs)
}

func sendCSV(t *testing.T, client *http.Client, base string) string {
	t.Helper()
	status, body := call(t, client, http.MethodPost, base+"/api/files?name=a.csv", "", dataCSV)
	require.Equal(t, http.StatusCreated, status)
	return fileIDOf(t, body)
}

func columnTypes(t *testing.T, body string) map[string]string {
	t.Helper()
	var table struct{ Columns []struct{ Name, Type string } }
	require.NoError(t, json.Unmarshal([]byte(body), &table))
	types := map[string]string{}
	for _, column := range table.Columns {
		types[column.Name] = column.Type
	}
	return types
}

func rowCodes(t *testing.T, body string) []any {
	t.Helper()
	var page struct{ Items []map[string]any }
	require.NoError(t, json.Unmarshal([]byte(body), &page))
	codes := make([]any, 0, len(page.Items))
	for _, item := range page.Items {
		codes = append(codes, item["code"])
	}
	return codes
}

func Test_App_DataFiles_administrator(t *testing.T) {
	base, stop := setupDataFilesApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	file := base + "/api/files/" + sendCSV(t, admin, base)

	status, body := call(t, admin, http.MethodGet, file+"/columns", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, map[string]string{"code": "text", "n": "integer"}, columnTypes(t, body))
	assert.Contains(t, body, `"rows":2`)

	status, body = call(t, admin, http.MethodGet, file+"/rows", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, []any{"01234", "02000"}, rowCodes(t, body))

	require.NoError(t, stop())
}

func Test_App_DataFiles_visitor(t *testing.T) {
	base, stop := setupDataFilesApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	visitor := setupBrowser(t)
	fileID := sendCSV(t, admin, base)
	file := base + "/api/files/" + fileID
	assert.Equal(t, http.StatusNotFound, statusOf(t, visitor, file+"/rows"))

	record := base + "/api/table/items/" + setupItem(t, base, admin, `{"title":"open","cover":"`+fileID+`"}`)

	resp, body := send(t, visitor, http.MethodGet, file+"/rows")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []any{"01234", "02000"}, rowCodes(t, body))

	status, _ := call(t, admin, http.MethodPatch, record, "", `{"title":"closed","_version":1}`)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, http.StatusNotFound, statusOf(t, visitor, file+"/rows"))

	require.NoError(t, stop())
}

func Test_App_DataFiles_private(t *testing.T) {
	base, stop := setupDataFilesApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	visitor := setupBrowser(t)
	fileID := sendCSV(t, admin, base)
	file := base + "/api/files/" + fileID
	setupItem(t, base, admin, `{"title":"open","cover":"`+fileID+`"}`)
	require.Equal(t, http.StatusOK, statusOf(t, visitor, file+"/rows"))

	status, _ := call(t, admin, http.MethodPatch, file, "", `{"private":true,"_version":1}`)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, http.StatusNotFound, statusOf(t, visitor, file+"/rows"))
	assert.Equal(t, http.StatusOK, statusOf(t, admin, file+"/rows"))

	require.NoError(t, stop())
}

func Test_App_DataFiles_correction(t *testing.T) {
	base, stop := setupDataFilesApp(t)
	admin := setupDemoAs(t, base, "demo-admin")
	editor := setupDemoAs(t, base, "demo-editor")
	fileID := sendCSV(t, editor, base)
	file := base + "/api/files/" + fileID

	status, _ := call(t, editor, http.MethodPatch, file, "", `{"columns":{"code":"integer"},"_version":1}`)
	require.Equal(t, http.StatusOK, status)
	status, body := call(t, editor, http.MethodGet, file+"/columns", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "integer", columnTypes(t, body)["code"])

	setupItem(t, base, editor, `{"title":"open","cover":"`+fileID+`"}`)
	status, _ = call(t, editor, http.MethodPatch, file, "", `{"columns":{"code":"text"},"_version":2}`)
	assert.Equal(t, http.StatusForbidden, status)
	status, _ = call(t, admin, http.MethodPatch, file, "", `{"columns":{"code":"text"},"_version":2}`)
	assert.Equal(t, http.StatusOK, status)

	require.NoError(t, stop())
}
