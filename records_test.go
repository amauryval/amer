package amer_test

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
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
