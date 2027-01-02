//go:build authdemo

package amer_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/coder/websocket"
)

func Test_App_Run_demo(t *testing.T) {
	cases := []struct {
		name       string
		host       string
		wantStatus int
		wantBody   string
	}{
		{name: "a foreign host is refused", host: "example.test", wantStatus: http.StatusForbidden, wantBody: `{"code":"host_refused"}`},
		{name: "a loopback host is answered", host: "localhost", wantStatus: http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupOptions(t)
			options.Auth = amer.Auth{Demo: true}
			app, logs := setupApp(t, options)
			base, stop := startApp(t, app, logs)

			status, body := call(t, setupBrowser(t), http.MethodGet, base+"/api/version", c.host, "")

			assert.Equal(t, c.wantStatus, status)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, body)
			}
			require.NoError(t, stop())
		})
	}
}

func Test_App_Run_demoRoles(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")
	draft := base + "/api/schema/tables/draft"

	status, body := call(t, admin, http.MethodPut, draft, "", `{"version":0,"fields":[{"name":"title","type":"text"}],"api":true,"roles":{"editor":"write"}}`)
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"version":1}`, body)

	editor := setupDemoAs(t, base, "demo-editor")
	none := setupDemoAs(t, base, "demo-none")
	status, _ = call(t, editor, http.MethodPost, base+"/api/table/draft", "", `{"title":"a"}`)
	assert.Equal(t, http.StatusCreated, status)
	status, body = call(t, editor, http.MethodGet, base+"/api/table/draft", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"a"`)
	status, _ = call(t, none, http.MethodPost, base+"/api/table/draft", "", `{"title":"b"}`)
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = call(t, none, http.MethodGet, base+"/api/table/draft", "", "")
	assert.Equal(t, http.StatusNotFound, status)

	status, body = call(t, admin, http.MethodPut, draft, "", `{"version":1,"fields":[{"name":"title","type":"text"}],"api":true}`)
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"version":2}`, body)
	status, _ = call(t, editor, http.MethodPost, base+"/api/table/draft", "", `{"title":"c"}`)
	assert.Equal(t, http.StatusNotFound, status)

	require.NoError(t, stop())
}

func Test_App_Run_demoChannel(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	roles := []string{"reader"}
	app.Channel(amer.Channel{Name: "team", Roles: roles})
	roles[0] = "writer"
	base, stop := startApp(t, app, logs)
	reader := setupSocket(t, base, setupDemoAs(t, base, "demo-reader"))
	sendSocket(t, reader, `{"type":"subscribe","channels":["team"]}`)
	expectSocket(t, reader, `{"type":"subscribed"}`)
	require.NoError(t, stop())
}

func Test_App_Run_demoRealtime(t *testing.T) {
	options := setupNewOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")
	items := base + "/api/table/items"
	itemsTable := base + "/api/schema/tables/items"
	const fields = `"fields":[{"name":"title","type":"text"},{"name":"secret","type":"text"},{"name":"shown","type":"boolean"}],"api":true,"realtime":true`
	const changed = `{"type":"changed","table":"items"}`

	status, body := call(t, admin, http.MethodPut, itemsTable, "", `{"version":0,`+fields+`,"roles":{"editor":"write"},"public":{"fields":["title"],"where":{"shown":true}}}`)
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"version":1}`, body)
	status, body = call(t, admin, http.MethodPut, base+"/api/schema/tables/closed", "", `{"version":1,"fields":[{"name":"title","type":"text"}],"api":true,"realtime":true,"roles":{"editor":"write"}}`)
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"version":2}`, body)
	shown := setupItem(t, base, admin, `{"title":"a","secret":"s1","shown":true}`)

	editor := setupDemoAs(t, base, "demo-editor")
	none := setupDemoAs(t, base, "demo-none")
	editorSocket := setupSocket(t, base, editor)
	noneSocket := setupSocket(t, base, none)
	sendSocket(t, noneSocket, `{"type":"subscribe","tables":["closed"]}`)
	expectSocket(t, noneSocket, `{"type":"refused","code":"not_found","params":{"table":"closed"}}`)
	sendSocket(t, editorSocket, `{"type":"subscribe","tables":["items"]}`)
	expectSocket(t, editorSocket, `{"type":"subscribed"}`)
	sendSocket(t, noneSocket, `{"type":"subscribe","tables":["items"]}`)
	expectSocket(t, noneSocket, `{"type":"subscribed"}`)

	draft := setupItem(t, base, admin, `{"title":"b","secret":"s2","shown":false}`)
	expectSocket(t, editorSocket, changed)
	expectSilence(t, editorSocket)
	expectSilence(t, noneSocket)
	status, body = call(t, none, http.MethodGet, items, "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"a"`)
	assert.NotContains(t, body, `"title":"b"`)
	status, _ = call(t, none, http.MethodGet, base+"/api/table/closed", "", "")
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = call(t, admin, http.MethodPatch, items+"/"+shown, "", `{"secret":"s3","_version":1}`)
	require.Equal(t, http.StatusOK, status)
	expectSocket(t, editorSocket, changed)
	expectSilence(t, editorSocket)
	expectSilence(t, noneSocket)

	status, _ = call(t, admin, http.MethodPatch, items+"/"+draft, "", `{"shown":true,"_version":1}`)
	require.Equal(t, http.StatusOK, status)
	expectSocket(t, editorSocket, changed)
	expectSilence(t, editorSocket)
	expectSocket(t, noneSocket, changed)
	expectSilence(t, noneSocket)
	status, body = call(t, none, http.MethodGet, items, "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"b"`)
	assert.NotContains(t, body, `"secret"`)

	status, body = call(t, admin, http.MethodPut, itemsTable, "", `{"version":2,`+fields+`,"public":{"fields":["title"],"where":{"shown":true}}}`)
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"version":3}`, body)
	status, body = call(t, editor, http.MethodGet, items, "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"b"`)
	assert.NotContains(t, body, `"secret"`)

	expectSocket(t, editorSocket, changed)
	expectSocket(t, noneSocket, changed)
	expectSilence(t, editorSocket)
	expectSilence(t, noneSocket)
	setupItem(t, base, admin, `{"title":"c","secret":"s4","shown":false}`)
	expectSilence(t, editorSocket)
	status, _ = call(t, admin, http.MethodPatch, items+"/"+shown, "", `{"title":"a2","_version":2}`)
	require.Equal(t, http.StatusOK, status)
	expectSocket(t, editorSocket, changed)
	expectSilence(t, editorSocket)
	require.NoError(t, stop())
}

func setupDemoAs(t *testing.T, base, account string) *http.Client {
	t.Helper()
	browser := setupBrowser(t)
	resp, _ := send(t, browser, http.MethodGet, base+"/api/auth/login?account="+account+"&return_to=/admin/")
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return browser
}

func setupItem(t *testing.T, base string, client *http.Client, values string) string {
	t.Helper()
	status, body := call(t, client, http.MethodPost, base+"/api/table/items", "", values)
	require.Equal(t, http.StatusCreated, status)
	var created struct{ Item amer.Record }
	require.NoError(t, json.Unmarshal([]byte(body), &created))
	return created.Item["id"].(string)
}

func expectSilence(t *testing.T, socket *websocket.Conn) {
	t.Helper()
	for range 2 {
		sendSocket(t, socket, `{"type":"subscribe","tables":["items"]}`)
		expectSocket(t, socket, `{"type":"subscribed"}`)
	}
}
