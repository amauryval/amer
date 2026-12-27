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
