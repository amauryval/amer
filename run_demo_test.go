//go:build authdemo

package amer_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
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
	status, _ = call(t, editor, http.MethodPost, base+"/api/t/draft", "", `{"title":"a"}`)
	assert.Equal(t, http.StatusCreated, status)
	status, body = call(t, editor, http.MethodGet, base+"/api/t/draft", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"a"`)
	status, _ = call(t, none, http.MethodPost, base+"/api/t/draft", "", `{"title":"b"}`)
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = call(t, none, http.MethodGet, base+"/api/t/draft", "", "")
	assert.Equal(t, http.StatusNotFound, status)

	status, body = call(t, admin, http.MethodPut, draft, "", `{"version":1,"fields":[{"name":"title","type":"text"}],"api":true}`)
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"version":2}`, body)
	status, _ = call(t, editor, http.MethodPost, base+"/api/t/draft", "", `{"title":"c"}`)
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

func setupDemoAs(t *testing.T, base, account string) *http.Client {
	t.Helper()
	browser := setupBrowser(t)
	resp, _ := send(t, browser, http.MethodGet, base+"/api/auth/login?account="+account+"&return_to=/_/")
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return browser
}
