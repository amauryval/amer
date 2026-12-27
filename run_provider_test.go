package amer_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
)

func Test_App_Run_providerDown(t *testing.T) {
	provider := authtest.New(t, "admin")
	provider.Down()
	options := setupOptions(t)
	options.Auth.Issuer = provider.URL()
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	browser := setupBrowser(t)

	version, _ := send(t, browser, http.MethodGet, base+"/api/version")
	assert.Equal(t, http.StatusOK, version.StatusCode)
	login, _ := send(t, browser, http.MethodGet, base+"/api/auth/login?return_to=/x%3Fa%3D1")
	assert.Equal(t, http.StatusFound, login.StatusCode)
	assert.Equal(t, "/x?a=1&sign_in=failed", login.Header.Get("Location"))

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/api/status", nil)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{Name: "goauth_session", Value: "stale"})
	status, _ := roundTrip(t, browser, req)
	assert.Equal(t, http.StatusServiceUnavailable, status.StatusCode)

	require.NoError(t, stop())
}
