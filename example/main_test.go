package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

var envKeys = []string{
	"PORT", "WORK_DIR", "AUTH_DEMO", "AUTH_PROVIDER", "AUTH_ISSUER", "AUTH_AUDIENCE", "AUTH_ADMIN_ROLE",
	"AUTH_REDIRECT_URL", "AUTH_CLIENT_SECRET", "AUTH_COOKIE_SECRET", "AUTH_COOKIE_SECRET_FILE",
}

func Test_envOptions(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		want    amer.Options
		wantErr string
	}{
		{name: "defaults", want: amer.Options{WorkDir: "data", Port: 3000}},
		{name: "port and work directory from the environment", env: map[string]string{"PORT": "8080", "WORK_DIR": "/srv/amer"}, want: amer.Options{WorkDir: "/srv/amer", Port: 8080}},
		{name: "a port that is not a number", env: map[string]string{"PORT": "abc"}, wantErr: "PORT"},
		{name: "demo", env: map[string]string{"AUTH_DEMO": "true"}, want: amer.Options{WorkDir: "data", Port: 3000, Auth: amer.Auth{Demo: true}}},
		{name: "provider from the environment", env: map[string]string{
			"AUTH_PROVIDER":           "pocketid",
			"AUTH_ISSUER":             "https://id.example.test",
			"AUTH_AUDIENCE":           "amer",
			"AUTH_ADMIN_ROLE":         "admin",
			"AUTH_REDIRECT_URL":       "https://amer.example.test/api/auth/callback",
			"AUTH_CLIENT_SECRET":      "client-secret",
			"AUTH_COOKIE_SECRET":      "cookie-secret",
			"AUTH_COOKIE_SECRET_FILE": "/run/secrets/cookie",
		}, want: amer.Options{WorkDir: "data", Port: 3000, Auth: amer.Auth{
			Provider:         "pocketid",
			Issuer:           "https://id.example.test",
			Audience:         "amer",
			AdminRole:        "admin",
			RedirectURL:      "https://amer.example.test/api/auth/callback",
			ClientSecret:     "client-secret",
			CookieSecret:     "cookie-secret",
			CookieSecretFile: "/run/secrets/cookie",
		}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupEnv(t, c.env)
			options, err := envOptions()
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, options)
		})
	}
}

func setupEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range envKeys {
		t.Setenv(key, env[key])
	}
}
