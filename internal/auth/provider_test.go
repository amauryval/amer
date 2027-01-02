package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
)

func serveRecorded(t *testing.T, handler http.HandlerFunc, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	return rec
}

func Test_New_providerDown(t *testing.T) {
	provider := authtest.New(t)
	signIn := setupDownSignIn(t, provider)
	handlers := signIn.Handlers()

	assert.Equal(t, provider.URL(), signIn.ProviderOrigin())
	assert.Equal(t, http.StatusOK, serveRecorded(t, handlers.Config, "/api/auth/config").Code)
	assert.Equal(t, http.StatusServiceUnavailable, serveRecorded(t, handlers.Session, "/api/auth/session").Code)
}

func Test_SignIn_providerDown_failedLogin(t *testing.T) {
	signIn := setupDownSignIn(t, authtest.New(t))
	target := "/api/auth/login?" + url.Values{"return_to": {"/x?a=1"}}.Encode()

	for _, handler := range []http.HandlerFunc{signIn.Handlers().Login, signIn.Handlers().Callback} {
		rec := serveRecorded(t, handler, target)

		assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
		assert.Empty(t, rec.Header().Get("Location"))
	}
}

func Test_SignIn_providerDown_caller(t *testing.T) {
	provider := authtest.New(t, "admin")
	cookie := setupSession(t, setupSignIn(t, setupSettings(provider.URL())))
	signIn := setupDownSignIn(t, provider)

	cases := []struct {
		name   string
		cookie bool
		other  bool
		want   Kind
	}{
		{name: "request with a session is unavailable", cookie: true, want: Unavailable},
		{name: "request without a session is a visitor", want: Visitor},
		{name: "request with other cookies only is a visitor", other: true, want: Visitor},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/", nil)
			if c.cookie {
				req.AddCookie(cookie)
			}
			if c.other {
				req.AddCookie(&http.Cookie{Name: "other", Value: "1"})
			}

			assert.Equal(t, c.want, signIn.Caller(httptest.NewRecorder(), req).Kind)
		})
	}
}

func Test_SignIn_providerDown_logout(t *testing.T) {
	signIn := setupDownSignIn(t, authtest.New(t))
	target := "/api/auth/logout?" + url.Values{"return_to": {"/x?a=1"}}.Encode()

	rec := serveRecorded(t, signIn.Handlers().Logout, target)

	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "/x?a=1", rec.Header().Get("Location"))
	cleared := map[string]*http.Cookie{}
	for _, cookie := range rec.Result().Cookies() {
		cleared[cookie.Name] = cookie
	}
	for _, name := range []string{sessionCookie, pendingCookie} {
		require.Contains(t, cleared, name)
		assert.Less(t, cleared[name].MaxAge, 0)
	}
}

func Test_SignIn_providerBack(t *testing.T) {
	provider := authtest.New(t)
	signIn := setupDownSignIn(t, provider)
	provider.Up()

	require.Eventually(t, func() bool {
		return serveRecorded(t, signIn.Handlers().Session, "/api/auth/session").Code == http.StatusOK
	}, 5*time.Second, 100*time.Millisecond)

	login := serveRecorded(t, signIn.Handlers().Login, "/api/auth/login?return_to=/admin/")
	assert.Equal(t, http.StatusFound, login.Code)
	assert.Contains(t, login.Header().Get("Location"), provider.URL()+"/authorize")
}

func Test_New_providerDownStopsWithContext(t *testing.T) {
	provider := authtest.New(t)
	provider.Down()
	ctx, cancel := context.WithCancel(t.Context())
	signIn, err := New(ctx, setupSettings(provider.URL()), true, "", noRoles, setupLogger())
	require.NoError(t, err)

	cancel()
	provider.Up()

	assert.Never(t, func() bool {
		return serveRecorded(t, signIn.Handlers().Session, "/api/auth/session").Code == http.StatusOK
	}, 2500*time.Millisecond, 100*time.Millisecond)
}

func Test_SignIn_secureCookies(t *testing.T) {
	provider := authtest.New(t)
	settings := setupSettings(provider.URL())
	settings.RedirectURL = "https://app.example.test"
	signIn := setupSignIn(t, settings)
	login := serveRecorded(t, signIn.Handlers().Login, "/api/auth/login?return_to=/x")

	provider.Down()
	down, err := New(t.Context(), settings, true, "", noRoles, setupLogger())
	require.NoError(t, err)
	logout := serveRecorded(t, down.Handlers().Logout, "/api/auth/logout?return_to=/x")

	for _, rec := range []*httptest.ResponseRecorder{login, logout} {
		require.NotEmpty(t, rec.Result().Cookies())
		for _, cookie := range rec.Result().Cookies() {
			assert.True(t, cookie.Secure, cookie.Name)
		}
	}
}
