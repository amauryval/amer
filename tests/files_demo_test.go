//go:build authdemo

package amer_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func pngBytes(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))))
	return buf.String()
}

func fileIDOf(t *testing.T, body string) string {
	t.Helper()
	var created struct{ Item amer.Record }
	require.NoError(t, json.Unmarshal([]byte(body), &created))
	return created.Item["id"].(string)
}

func Test_App_Files_held(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	setupChanges(t, options, setupPut(t, "items",
		`{"fields":[{"name":"title","type":"text"},{"name":"cover","type":"file"}],"api":true,`+
			`"public":{"fields":["title","cover"],"where":{"title":"open"}}}`))
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")
	visitor := setupBrowser(t)
	content := pngBytes(t)

	status, body := call(t, admin, http.MethodPost, base+"/api/files?name=a.png", "", content)
	require.Equal(t, http.StatusCreated, status)
	fileID := fileIDOf(t, body)
	file := base + "/api/files/" + fileID
	record := base + "/api/table/items/" + setupItem(t, base, admin, `{"title":"open","cover":"`+fileID+`"}`)

	resp, sent := send(t, visitor, http.MethodGet, file)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "image/png", resp.Header.Get("Content-Type"))
	assert.Equal(t, content, sent)

	status, _ = call(t, admin, http.MethodPatch, record, "", `{"title":"closed","_version":1}`)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, http.StatusNotFound, statusOf(t, visitor, file))

	status, _ = call(t, admin, http.MethodPatch, record, "", `{"title":"open","_version":2}`)
	require.Equal(t, http.StatusOK, status)
	status, _ = call(t, admin, http.MethodPatch, file, "", `{"private":true,"_version":1}`)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, http.StatusNotFound, statusOf(t, visitor, file))
	assert.Equal(t, http.StatusOK, statusOf(t, admin, file))

	require.NoError(t, stop())
}

func statusOf(t *testing.T, client *http.Client, target string) int {
	t.Helper()
	status, _ := call(t, client, http.MethodGet, target, "", "")
	return status
}
