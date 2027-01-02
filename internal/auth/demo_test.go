package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"

	"github.com/amauryval/goauth/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupDemo(roles ...string) *SignIn {
	return newDemo("", func() []string { return roles }, setupLogger())
}

func setupDemoCookie(t *testing.T, signIn *SignIn, account string) *http.Cookie {
	t.Helper()
	login := httptest.NewRecorder()
	signIn.Handlers().Login(login, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login?account="+account, nil))
	return demoCookieOf(t, login)
}

func Test_newDemo(t *testing.T) {
	signIn := setupDemo()
	handlers := signIn.Handlers()
	assert.Nil(t, handlers.Callback)
	assert.Empty(t, signIn.ProviderOrigin())

	visitor := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
	assert.Equal(t, Caller{Kind: Visitor}, signIn.Caller(httptest.NewRecorder(), visitor))

	login := httptest.NewRecorder()
	handlers.Login(login, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login?account=demo-admin", nil))
	require.Equal(t, http.StatusFound, login.Code)
	cookie := demoCookieOf(t, login)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)

	admin := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
	admin.AddCookie(cookie)
	assert.Equal(t, demoAdminCaller, signIn.Caller(httptest.NewRecorder(), admin))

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
	assert.Equal(t, "/admin/", logout.Header().Get("Location"))
	cleared := demoCookieOf(t, logout)
	assert.Less(t, cleared.MaxAge, 0)

	after := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
	after.AddCookie(cleared)
	assert.Equal(t, Caller{Kind: Visitor}, signIn.Caller(httptest.NewRecorder(), after))
}

var demoAdminCaller = Caller{Kind: SignedIn, ID: demoAdmin, Administrator: true, Roles: []string{"admin"}}

var demoChoiceLink = regexp.MustCompile(`<a href="[^"]*">([^<]+)</a>`)

var demoStyleBlock = regexp.MustCompile(`(?s)<style>(.*?)</style>`)

func demoListed(body string) []string {
	var names []string
	for _, match := range demoChoiceLink.FindAllStringSubmatch(body, -1) {
		names = append(names, match[1])
	}
	return names
}

func Test_newDemo_chooser(t *testing.T) {
	login := setupDemo("editor", "viewer").Handlers().Login
	target := "/api/auth/login?" + url.Values{"return_to": {"/admin/x?y=1"}}.Encode()
	rec := httptest.NewRecorder()

	login(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "default-src 'none'")
	body := rec.Body.String()
	style := demoStyleBlock.FindStringSubmatch(body)
	require.Len(t, style, 2)
	sum := sha256.Sum256([]byte(style[1]))
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	assert.Equal(t, []string{"demo-admin", "demo-editor", "demo-viewer", "demo-none"}, demoListed(body))
	assert.Contains(t, body, "return_to=%2Fadmin%2Fx%3Fy%3D1")
}

func Test_newDemo_accounts(t *testing.T) {
	cases := []struct {
		name    string
		account string
		want    Caller
	}{
		{name: "administrator account", account: demoAdmin, want: demoAdminCaller},
		{name: "role account is signed in with its role", account: "demo-a", want: Caller{Kind: SignedIn, ID: "demo-a", Roles: []string{"a"}}},
		{name: "account without role is signed in", account: demoNone, want: Caller{Kind: SignedIn, ID: demoNone}},
		{name: "unknown account is signed out", account: "nobody", want: Caller{Kind: Visitor}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := setupDemo("a")
			login := httptest.NewRecorder()
			signIn.Handlers().Login(login, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login?account="+c.account, nil))
			require.Equal(t, http.StatusFound, login.Code)
			assert.Equal(t, "/admin/", login.Header().Get("Location"))

			cookie := demoCookieOf(t, login)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
			req.AddCookie(cookie)

			assert.Equal(t, c.want, signIn.Caller(httptest.NewRecorder(), req))
		})
	}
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
		{name: "empty goes to the admin", returnTo: "", wantTarget: "/admin/"},
		{name: "protocol-relative goes to the admin", returnTo: "//x", wantTarget: "/admin/"},
		{name: "another origin goes to the admin", returnTo: "https://x", wantTarget: "/admin/"},
		{name: "backslash goes to the admin", returnTo: `/\x`, wantTarget: "/admin/"},
		{name: "a path of this instance is kept", returnTo: "/admin/x?y=1", wantTarget: "/admin/x?y=1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			login := setupDemo("a").Handlers().Login
			target := "/api/auth/login?" + url.Values{"account": {"demo-a"}, "return_to": {c.returnTo}}.Encode()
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

			_, err := New(t.Context(), settings, true, "", noRoles, setupLogger())

			assert.EqualError(t, err, "sign-in: AUTH_DEMO simulates the sign-in: unset "+c.wantErr)
		})
	}
}

func Test_New_demoLoopback(t *testing.T) {
	_, err := New(t.Context(), Settings{Demo: true}, false, "", noRoles, setupLogger())

	assert.EqualError(t, err, "sign-in: AUTH_DEMO simulates the sign-in: it runs on a loopback host only")
}

func Test_newDemo_chooserAccounts(t *testing.T) {
	cases := []struct {
		name  string
		roles []string
		want  []string
	}{
		{name: "administrator and the account without role", want: []string{"demo-admin", "demo-none"}},
		{name: "role named admin is not listed twice", roles: []string{"admin"}, want: []string{"demo-admin", "demo-none"}},
		{name: "role named none is not listed twice", roles: []string{"none"}, want: []string{"demo-admin", "demo-none"}},
		{name: "roles listed in the order given", roles: []string{"viewer", "editor"}, want: []string{"demo-admin", "demo-viewer", "demo-editor", "demo-none"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			setupDemo(c.roles...).Handlers().Login(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login", nil))

			assert.Equal(t, c.want, demoListed(rec.Body.String()))
		})
	}
}

func Test_newDemo_chooserAskedEachTime(t *testing.T) {
	roles := []string{"a"}
	login := newDemo("", func() []string { return roles }, setupLogger()).Handlers().Login
	first := httptest.NewRecorder()
	login(first, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login", nil))
	roles = []string{"b"}
	second := httptest.NewRecorder()
	login(second, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login", nil))

	assert.Equal(t, []string{"demo-admin", "demo-a", "demo-none"}, demoListed(first.Body.String()))
	assert.Equal(t, []string{"demo-admin", "demo-b", "demo-none"}, demoListed(second.Body.String()))
}

func Test_newDemo_unknownAccount(t *testing.T) {
	signIn := setupDemo("a")
	login := httptest.NewRecorder()

	signIn.Handlers().Login(login, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login?account=nobody", nil))

	assert.Equal(t, http.StatusFound, login.Code)
	assert.Less(t, demoCookieOf(t, login).MaxAge, 0)
}

func Test_newDemo_roleWithdrawn(t *testing.T) {
	roles := []string{"a"}
	signIn := newDemo("", func() []string { return roles }, setupLogger())
	cookie := setupDemoCookie(t, signIn, "demo-a")
	roles = nil
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
	req.AddCookie(cookie)

	assert.Equal(t, Caller{Kind: SignedIn, ID: "demo-a", Roles: []string{"a"}}, signIn.Caller(httptest.NewRecorder(), req))
}

func Test_newDemo_session(t *testing.T) {
	cases := []struct {
		name           string
		account        string
		wantAuthorized bool
		wantRoles      []string
	}{
		{name: "administrator is authorized", account: demoAdmin, wantAuthorized: true, wantRoles: []string{"admin"}},
		{name: "role is not authorized", account: "demo-a", wantRoles: []string{"a"}},
		{name: "account without role", account: demoNone},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := setupDemo("a")
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/session", nil)
			req.AddCookie(setupDemoCookie(t, signIn, c.account))
			rec := httptest.NewRecorder()

			signIn.Handlers().Session(rec, req)

			var info types.SessionInfo
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &info))
			assert.True(t, info.LoggedIn)
			assert.Equal(t, c.wantAuthorized, info.Authorized)
			assert.Equal(t, c.wantRoles, roleNames(info.Roles))
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		})
	}
}
