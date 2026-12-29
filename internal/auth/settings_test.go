package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth/authtest"
)

func Test_New_settings(t *testing.T) {
	const issuer = "https://id.example.test"
	modified := func(change func(*Settings)) Settings {
		settings := setupSettings(issuer)
		change(&settings)
		return settings
	}
	cases := []struct {
		name     string
		settings Settings
		wantErr  string
	}{
		{
			name:     "nothing set",
			settings: Settings{},
			wantErr:  "sign-in: missing AUTH_PROVIDER, AUTH_ISSUER, AUTH_AUDIENCE, AUTH_REDIRECT_URL, AUTH_CLIENT_SECRET, AUTH_COOKIE_SECRET or AUTH_COOKIE_SECRET_FILE",
		},
		{
			name:     "both secret forms",
			settings: modified(func(s *Settings) { s.CookieSecretFile = "cookie-secret" }),
			wantErr:  "sign-in: AUTH_COOKIE_SECRET and AUTH_COOKIE_SECRET_FILE are exclusive: set one",
		},
		{
			name:     "short secret",
			settings: modified(func(s *Settings) { s.CookieSecret = "short" }),
			wantErr:  "sign-in: AUTH_COOKIE_SECRET must be at least 32 bytes",
		},
		{
			name:     "redirect without a scheme",
			settings: modified(func(s *Settings) { s.RedirectURL = "/relative" }),
			wantErr:  "sign-in: AUTH_REDIRECT_URL must be an absolute http or https URL",
		},
		{
			name:     "redirect of another scheme",
			settings: modified(func(s *Settings) { s.RedirectURL = "ftp://127.0.0.1" }),
			wantErr:  "sign-in: AUTH_REDIRECT_URL must be an absolute http or https URL",
		},
		{
			name:     "issuer not an address",
			settings: modified(func(s *Settings) { s.Issuer = "not-an-address" }),
			wantErr:  "sign-in: AUTH_ISSUER must be an absolute http or https URL",
		},
		{
			name:     "issuer over http on a public host",
			settings: modified(func(s *Settings) { s.Issuer = "http://id.example.test" }),
			wantErr:  "sign-in: set up the provider: AUTH_ISSUER must be https, but on a loopback address",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := New(t.Context(), c.settings, true, "", noRoles, setupLogger())

			require.Error(t, err)
			assert.EqualError(t, err, c.wantErr)
			assert.NotContains(t, err.Error(), testClientSecret)
			assert.NotContains(t, err.Error(), testCookieSecret)
		})
	}
}

func Test_New_provider(t *testing.T) {
	cases := []struct {
		name       string
		provider   string
		secretFile string
		wantErr    string
	}{
		{name: "a secret read from a file works", secretFile: testCookieSecret},
		{name: "short secret file", secretFile: "short", wantErr: "sign-in: set up the provider: AUTH_COOKIE_SECRET_FILE must hold at least 32 bytes"},
		{name: "unknown provider name", provider: "nope", wantErr: "sign-in: set up the provider"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			provider := authtest.New(t, "admin")
			settings := setupSettings(provider.URL())
			if c.provider != "" {
				settings.Provider = c.provider
			}
			if c.secretFile != "" {
				settings.CookieSecret = ""
				settings.CookieSecretFile = setupSecretFile(t, c.secretFile)
			}

			signIn, err := New(t.Context(), settings, true, "", noRoles, setupLogger())

			if c.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, c.wantErr)
				assert.NotContains(t, err.Error(), testClientSecret)
				assert.NotContains(t, err.Error(), testCookieSecret)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, provider.URL(), signIn.ProviderOrigin())
			handlers := signIn.Handlers()
			assert.NotNil(t, handlers.Config)
			assert.NotNil(t, handlers.Session)
			assert.NotNil(t, handlers.Login)
			assert.NotNil(t, handlers.Callback)
			assert.NotNil(t, handlers.Logout)
		})
	}
}
