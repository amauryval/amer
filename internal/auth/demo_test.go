package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/amauryval/goauth/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_newDemo(t *testing.T) {
	signIn := newDemo(setupLogger())
	handlers := signIn.Handlers()
	assert.Nil(t, handlers.Callback)
	assert.Empty(t, signIn.ProviderOrigin())

	visitor := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
	assert.Equal(t, Visitor, signIn.Caller(httptest.NewRecorder(), visitor))

	login := httptest.NewRecorder()
	handlers.Login(login, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login", nil))
	require.Equal(t, http.StatusFound, login.Code)
	cookie := demoCookieOf(t, login)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)

	admin := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
	admin.AddCookie(cookie)
	assert.Equal(t, Administrator, signIn.Caller(httptest.NewRecorder(), admin))

	session := httptest.NewRecorder()
	handlers.Session(session, admin)
	var info types.SessionInfo
	require.NoError(t, json.Unmarshal(session.Body.Bytes(), &info))
	assert.True(t, info.LoggedIn)
	assert.True(t, info.Authorized)
	require.NotNil(t, info.User)
	assert.Equal(t, "demo", info.User.Provider)

	logout := httptest.NewRecorder()
	handlers.Logout(logout, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/auth/logout", nil))
	require.Equal(t, http.StatusFound, logout.Code)
	assert.Equal(t, "/_/", logout.Header().Get("Location"))
	cleared := demoCookieOf(t, logout)
	assert.Less(t, cleared.MaxAge, 0)

	after := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
	after.AddCookie(cleared)
	assert.Equal(t, Visitor, signIn.Caller(httptest.NewRecorder(), after))
}

func demoCookieOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == demoCookie {
			return cookie
		}
	}
	require.FailNow(t, "no simulated session cookie")
	return nil
}

func Test_newDemo_returnTo(t *testing.T) {
	cases := []struct {
		name       string
		returnTo   string
		wantTarget string
	}{
		{name: "empty goes to the admin", returnTo: "", wantTarget: "/_/"},
		{name: "protocol-relative goes to the admin", returnTo: "//x", wantTarget: "/_/"},
		{name: "another origin goes to the admin", returnTo: "https://x", wantTarget: "/_/"},
		{name: "backslash goes to the admin", returnTo: `/\x`, wantTarget: "/_/"},
		{name: "a path of this instance is kept", returnTo: "/_/x?y=1", wantTarget: "/_/x?y=1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			login := newDemo(setupLogger()).Handlers().Login
			target := "/api/auth/login?" + url.Values{"return_to": {c.returnTo}}.Encode()
			rec := httptest.NewRecorder()

			login(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

			assert.Equal(t, http.StatusFound, rec.Code)
			assert.Equal(t, c.wantTarget, rec.Header().Get("Location"))
		})
	}
}

func Test_New_demoSettings(t *testing.T) {
	cases := []struct {
		name     string
		settings Settings
		wantErr  string
	}{
		{name: "provider set", settings: Settings{Provider: "pocketid"}, wantErr: "AUTH_PROVIDER"},
		{name: "issuer set", settings: Settings{Issuer: "https://id.example.test"}, wantErr: "AUTH_ISSUER"},
		{name: "audience set", settings: Settings{Audience: "client"}, wantErr: "AUTH_AUDIENCE"},
		{name: "admin role set", settings: Settings{AdminRole: "boss"}, wantErr: "AUTH_ADMIN_ROLE"},
		{name: "redirect set", settings: Settings{RedirectURL: "http://127.0.0.1"}, wantErr: "AUTH_REDIRECT_URL"},
		{name: "client secret set", settings: Settings{ClientSecret: "s"}, wantErr: "AUTH_CLIENT_SECRET"},
		{name: "cookie secret set", settings: Settings{CookieSecret: testCookieSecret}, wantErr: "AUTH_COOKIE_SECRET"},
		{name: "cookie secret file set", settings: Settings{CookieSecretFile: "cookie-secret"}, wantErr: "AUTH_COOKIE_SECRET_FILE"},
		{name: "several set", settings: Settings{Provider: "pocketid", Issuer: "https://id.example.test"}, wantErr: "AUTH_PROVIDER, AUTH_ISSUER"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			settings := c.settings
			settings.Demo = true

			_, err := New(t.Context(), settings, true, setupLogger())

			assert.EqualError(t, err, "sign-in: AUTH_DEMO simulates the sign-in: unset "+c.wantErr)
		})
	}
}

func Test_New_demoLoopback(t *testing.T) {
	_, err := New(t.Context(), Settings{Demo: true}, false, setupLogger())

	assert.EqualError(t, err, "sign-in: AUTH_DEMO simulates the sign-in: it runs on a loopback host only")
}
