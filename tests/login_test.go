package amer_test

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/amauryval/goauth/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupBrowser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	return &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func send(t *testing.T, client *http.Client, method, target string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, target, nil)
	require.NoError(t, err)

	return roundTrip(t, client, req)
}

func login(t *testing.T, client *http.Client, base, returnTo string) *http.Response {
	t.Helper()
	start, _ := send(t, client, http.MethodGet, base+"/api/auth/login?return_to="+url.QueryEscape(returnTo))
	require.Equal(t, http.StatusFound, start.StatusCode)
	authorize, _ := send(t, client, http.MethodGet, start.Header.Get("Location"))
	require.Equal(t, http.StatusFound, authorize.StatusCode)
	callback, _ := send(t, client, http.MethodGet, atInstance(t, base, authorize.Header.Get("Location")))

	return callback
}

func setupAdmin(t *testing.T, base string) *http.Client {
	t.Helper()
	browser := setupBrowser(t)
	require.Equal(t, http.StatusFound, login(t, browser, base, "/admin/").StatusCode)

	return browser
}

func atInstance(t *testing.T, base, location string) string {
	t.Helper()
	target, err := url.Parse(location)
	require.NoError(t, err)

	return base + target.RequestURI()
}

func assertCookies(t *testing.T, resp *http.Response, secure bool) {
	t.Helper()
	cookies := resp.Cookies()
	require.NotEmpty(t, cookies)
	for _, cookie := range cookies {
		assert.True(t, cookie.HttpOnly, cookie.Name)
		assert.Equal(t, secure, cookie.Secure, cookie.Name)
	}
}

func Test_App_Login(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	base, _ := startApp(t, app, logs)
	browser := setupBrowser(t)

	callback := login(t, browser, base, "/admin/x")

	assert.Equal(t, http.StatusFound, callback.StatusCode)
	assert.Equal(t, "/admin/x", callback.Header.Get("Location"))
	assertCookies(t, callback, false)

	session, sessionBody := send(t, browser, http.MethodGet, base+"/api/auth/session")
	require.Equal(t, http.StatusOK, session.StatusCode)
	var info types.SessionInfo
	require.NoError(t, json.Unmarshal([]byte(sessionBody), &info))
	assert.True(t, info.LoggedIn)
	assert.True(t, info.Authorized)
	assert.Equal(t, []types.Role{types.RoleAdmin}, info.Roles)

	status, _ := send(t, browser, http.MethodGet, base+"/api/status")
	assert.Equal(t, http.StatusOK, status.StatusCode)

	logout, _ := send(t, browser, http.MethodPost, base+"/api/auth/logout")
	require.Equal(t, http.StatusFound, logout.StatusCode)
	end, err := url.Parse(logout.Header.Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, strings.TrimPrefix(options.Auth.Issuer, "http://"), end.Host)
	assert.Equal(t, "/end-session", end.Path)
	assert.Equal(t, "http://127.0.0.1/api/auth/signed-out", end.Query().Get("post_logout_redirect_uri"))

	after, _ := send(t, browser, http.MethodGet, base+"/api/status")
	assert.Equal(t, http.StatusUnauthorized, after.StatusCode)
}

func Test_App_Login_wrongState(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	base, _ := startApp(t, app, logs)
	browser := setupBrowser(t)
	send(t, browser, http.MethodGet, base+"/api/auth/login?return_to=/admin/x")

	callback, _ := send(t, browser, http.MethodGet, base+"/api/auth/callback?code=code&state=wrong")

	assert.Equal(t, http.StatusFound, callback.StatusCode)
	assert.Equal(t, "/admin/x?sign_in=expired", callback.Header.Get("Location"))
}

func Test_App_Login_secureCookie(t *testing.T) {
	options := setupOptions(t)
	options.Auth.RedirectURL = "https://127.0.0.1"
	app, logs := setupApp(t, options)
	base, _ := startApp(t, app, logs)

	start := login(t, setupBrowser(t), base, "/admin/x")

	assert.Equal(t, http.StatusFound, start.StatusCode)
	assertCookies(t, start, true)
}
