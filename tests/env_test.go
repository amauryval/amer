package amer_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/env"
)

var envKeys = []string{
	env.WorkDir, env.Host, env.Port, env.TrustedProxy, env.BasePath, env.FrontDir, env.MigrationsDir,
	env.WriteMigrations, env.Demo,
	auth.ProviderEnv, auth.IssuerEnv, auth.AudienceEnv, auth.AdminRoleEnv, auth.RedirectURLEnv,
	auth.ClientSecretEnv, auth.CookieSecretEnv, auth.CookieSecretFileEnv, auth.DemoEnv,
	"ARCHIVE_KEY", "ARCHIVE_S3_ENDPOINT", "ARCHIVE_S3_BUCKET", "ARCHIVE_S3_REGION",
	"ARCHIVE_S3_PREFIX", "ARCHIVE_S3_ACCESS_KEY", "ARCHIVE_S3_SECRET_KEY",
}

func setupEnvVars(t *testing.T, values map[string]string) {
	t.Helper()
	for _, key := range envKeys {
		t.Setenv(key, values[key])
	}
}

func Test_OptionsFromEnv_defaults(t *testing.T) {
	setupEnvVars(t, nil)

	options, err := amer.OptionsFromEnv()

	require.NoError(t, err)
	assert.Equal(t, "data", options.WorkDir)
	assert.Equal(t, "127.0.0.1", options.Host)
	assert.Equal(t, 3000, options.Port)
	assert.False(t, options.Demo)
	assert.Empty(t, options.BasePath)
	assert.Empty(t, options.TrustedProxies)
	assert.Nil(t, options.Front)
	assert.Nil(t, options.Migrations)
	assert.Empty(t, options.WriteMigrations)
}

func Test_OptionsFromEnv_all(t *testing.T) {
	setupEnvVars(t, map[string]string{
		env.WorkDir: "/srv/work", env.Host: "0.0.0.0", env.Port: "8080",
		env.TrustedProxy: "10.0.0.1, 172.20.0.0/24", env.BasePath: "/amer",
		env.FrontDir: t.TempDir(), env.MigrationsDir: t.TempDir(), env.Demo: "true",
		auth.ProviderEnv: "pocketid", auth.IssuerEnv: "https://id.example", auth.AudienceEnv: "amer",
		auth.AdminRoleEnv: "boss", auth.RedirectURLEnv: "https://app.example/callback",
		auth.ClientSecretEnv: "secret", auth.CookieSecretEnv: "0123456789abcdef0123456789abcdef",
		"ARCHIVE_KEY": "0123456789abcdef0123456789abcdef", "ARCHIVE_S3_ENDPOINT": "https://s3.example",
		"ARCHIVE_S3_BUCKET": "backups", "ARCHIVE_S3_REGION": "eu-west-1", "ARCHIVE_S3_PREFIX": "amer/",
		"ARCHIVE_S3_ACCESS_KEY": "access", "ARCHIVE_S3_SECRET_KEY": "secret",
	})

	options, err := amer.OptionsFromEnv()

	require.NoError(t, err)
	assert.Equal(t, "/srv/work", options.WorkDir)
	assert.Equal(t, "0.0.0.0", options.Host)
	assert.Equal(t, 8080, options.Port)
	assert.Equal(t, []string{"10.0.0.1", "172.20.0.0/24"}, options.TrustedProxies)
	assert.Equal(t, "/amer", options.BasePath)
	assert.True(t, options.Demo)
	assert.NotNil(t, options.Front)
	assert.NotNil(t, options.Migrations)
	assert.Equal(t, "pocketid", options.Auth.Provider)
	assert.Equal(t, "https://id.example", options.Auth.Issuer)
	assert.Equal(t, "amer", options.Auth.Audience)
	assert.Equal(t, "boss", options.Auth.AdminRole)
	assert.Equal(t, "https://app.example/callback", options.Auth.RedirectURL)
	assert.Equal(t, "secret", options.Auth.ClientSecret)
	assert.Equal(t, "0123456789abcdef0123456789abcdef", options.Auth.CookieSecret)
	assert.Equal(t, "backups", options.Archives.Bucket)
	assert.Equal(t, "eu-west-1", options.Archives.Region)
	assert.Equal(t, "amer/", options.Archives.Prefix)
	assert.Equal(t, "access", options.Archives.AccessKey)
	assert.Equal(t, "secret", options.Archives.SecretKey)
}

func Test_OptionsFromEnv_writeMigrations(t *testing.T) {
	directory := t.TempDir()
	setupEnvVars(t, map[string]string{env.WriteMigrations: "true", env.MigrationsDir: directory})

	options, err := amer.OptionsFromEnv()

	require.NoError(t, err)
	assert.Equal(t, directory, options.WriteMigrations)
	assert.Nil(t, options.Migrations)
}

func Test_OptionsFromEnv_refused(t *testing.T) {
	cases := []struct {
		name    string
		values  map[string]string
		wantMsg string
	}{
		{name: "port", values: map[string]string{env.Port: "abc"}, wantMsg: env.Port},
		{name: "demo", values: map[string]string{env.Demo: "peut"}, wantMsg: env.Demo},
		{name: "auth demo", values: map[string]string{auth.DemoEnv: "peut"}, wantMsg: auth.DemoEnv},
		{name: "write migrations", values: map[string]string{env.WriteMigrations: "peut"}, wantMsg: env.WriteMigrations},
		{name: "write migrations without directory", values: map[string]string{env.WriteMigrations: "true"},
			wantMsg: "WRITE_MIGRATIONS needs MIGRATIONS_DIR"},
		{name: "front directory missing", values: map[string]string{env.FrontDir: filepath.Join(t.TempDir(), "missing")},
			wantMsg: env.FrontDir},
		{name: "migrations directory missing", values: map[string]string{env.MigrationsDir: filepath.Join(t.TempDir(), "missing")},
			wantMsg: env.MigrationsDir},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupEnvVars(t, c.values)

			_, err := amer.OptionsFromEnv()

			assert.ErrorContains(t, err, c.wantMsg)
		})
	}
}
