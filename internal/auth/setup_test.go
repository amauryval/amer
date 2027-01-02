package auth

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
)

const (
	testClientSecret = "client-secret"
	testCookieSecret = "0123456789abcdef0123456789abcdef"
	testSessionName  = "goauth_session"
)

func setupLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func setupSettings(issuer string) Settings {
	return Settings{
		Provider:     "pocketid",
		Issuer:       issuer,
		Audience:     authtest.ClientID,
		ClientSecret: testClientSecret,
		RedirectURL:  "http://127.0.0.1",
		CookieSecret: testCookieSecret,
	}
}

func noRoles() []string { return nil }

func setupSignIn(t *testing.T, settings Settings) *SignIn {
	t.Helper()
	signIn, err := New(t.Context(), settings, true, "", noRoles, setupLogger())
	require.NoError(t, err)
	return signIn
}

func setupSession(t *testing.T, signIn *SignIn) *http.Cookie {
	t.Helper()
	pending := httptest.NewRecorder()
	signIn.Handlers().Login(pending, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/login?return_to=/admin/", nil))
	require.Equal(t, http.StatusFound, pending.Code)

	browser := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	authorizeRequest, err := http.NewRequestWithContext(t.Context(), http.MethodGet, pending.Header().Get("Location"), nil)
	require.NoError(t, err)
	authorize, err := browser.Do(authorizeRequest)
	require.NoError(t, err)
	require.NoError(t, authorize.Body.Close())
	require.Equal(t, http.StatusFound, authorize.StatusCode)

	back, err := url.Parse(authorize.Header.Get("Location"))
	require.NoError(t, err)
	callback := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, back.RequestURI(), nil)
	for _, cookie := range pending.Result().Cookies() {
		request.AddCookie(cookie)
	}
	signIn.Handlers().Callback(callback, request)
	require.Equal(t, http.StatusFound, callback.Code)

	for _, cookie := range callback.Result().Cookies() {
		if cookie.Name == testSessionName {
			return cookie
		}
	}
	require.FailNow(t, "the callback sets no session cookie")
	return nil
}

func setupSecretFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cookie-secret")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func setupDownSignIn(t *testing.T, provider *authtest.Provider) *SignIn {
	t.Helper()
	provider.Down()
	signIn, err := New(t.Context(), setupSettings(provider.URL()), true, "", noRoles, setupLogger())
	require.NoError(t, err)
	return signIn
}
