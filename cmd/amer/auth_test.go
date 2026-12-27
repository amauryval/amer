package main

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/auth"
)

const authCookieSecret = "0123456789abcdef0123456789abcdef"

func Test_parseOptions_auth(t *testing.T) {
	environment := map[string]string{
		auth.ProviderEnv:     "pocketid",
		auth.IssuerEnv:       "https://id.example.test",
		auth.AudienceEnv:     "client",
		auth.AdminRoleEnv:    "boss",
		auth.RedirectURLEnv:  "https://app.example.test",
		auth.ClientSecretEnv: "client-secret",
		auth.CookieSecretEnv: authCookieSecret,
	}
	cases := []struct {
		name     string
		env      map[string]string
		args     []string
		wantAuth amer.Auth
	}{
		{
			name: "settings from the environment",
			env:  environment,
			wantAuth: amer.Auth{
				Provider: "pocketid", Issuer: "https://id.example.test", Audience: "client", AdminRole: "boss",
				RedirectURL: "https://app.example.test", ClientSecret: "client-secret", CookieSecret: authCookieSecret,
			},
		},
		{
			name: "flags over environment, the secrets still from it",
			env:  environment,
			args: []string{"-auth-provider", "zitadel", "-auth-issuer", "https://other.example.test", "-auth-audience", "other", "-auth-admin-role", "root", "-auth-demo=false"},
			wantAuth: amer.Auth{
				Provider: "zitadel", Issuer: "https://other.example.test", Audience: "other", AdminRole: "root",
				RedirectURL: "https://app.example.test", ClientSecret: "client-secret", CookieSecret: authCookieSecret,
			},
		},
		{
			name:     "simulated sign-in by environment",
			env:      map[string]string{auth.DemoEnv: "true"},
			wantAuth: amer.Auth{Demo: true},
		},
		{
			name:     "simulated sign-in by flag",
			args:     []string{"-auth-demo"},
			wantAuth: amer.Auth{Demo: true},
		},
		{
			name:     "cookie secret read from a file",
			env:      map[string]string{auth.CookieSecretFileEnv: "/run/secrets/cookie"},
			wantAuth: amer.Auth{CookieSecretFile: "/run/secrets/cookie"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, c.env)

			options, err := parseOptions(commandServe, c.args, io.Discard)

			require.NoError(t, err)
			assert.Equal(t, c.wantAuth, options.Auth)
		})
	}
}

func Test_parseOptions_authRefused(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "redirect address is not a flag", args: []string{"-auth-redirect-url", "https://app.example.test"}},
		{name: "client secret is not a flag", args: []string{"-auth-client-secret", "client-secret"}},
		{name: "cookie secret is not a flag", args: []string{"-auth-cookie-secret", authCookieSecret}},
		{name: "cookie secret file is not a flag", args: []string{"-auth-cookie-secret-file", "cookie"}},
		{name: "simulated sign-in takes no other value", args: []string{"-auth-demo=maybe"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, nil)

			_, err := parseOptions(commandServe, c.args, io.Discard)

			assert.ErrorIs(t, err, errUsage)
		})
	}
}

func Test_envDemo(t *testing.T) {
	t.Chdir(t.TempDir())
	setupEnv(t, map[string]string{auth.DemoEnv: "maybe"})

	_, err := parseOptions(commandServe, nil, io.Discard)

	assert.EqualError(t, err, `AUTH_DEMO="maybe": expected true or false`)
}
