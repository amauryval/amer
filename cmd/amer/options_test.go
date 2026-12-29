package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	vars "github.com/amauryval/amer/internal/env"
)

var archiveEnvKeys = []string{
	"ARCHIVE_KEY", "ARCHIVE_S3_ENDPOINT", "ARCHIVE_S3_BUCKET", "ARCHIVE_S3_REGION",
	"ARCHIVE_S3_PREFIX", "ARCHIVE_S3_ACCESS_KEY", "ARCHIVE_S3_SECRET_KEY",
}

func setupEnv(t *testing.T, env map[string]string) {
	t.Helper()
	keys := append([]string{
		vars.WorkDir, vars.Host, vars.Port, logLevelEnv, vars.TrustedProxy, vars.FrontDir, vars.MigrationsDir, vars.WriteMigrations, vars.Demo, vars.BasePath,
		auth.ProviderEnv, auth.IssuerEnv, auth.AudienceEnv, auth.AdminRoleEnv, auth.RedirectURLEnv,
		auth.ClientSecretEnv, auth.CookieSecretEnv, auth.CookieSecretFileEnv, auth.DemoEnv,
	}, archiveEnvKeys...)
	for _, key := range keys {
		t.Setenv(key, env[key])
	}
}

func setupDataDir(t *testing.T) string {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)

	return filepath.Join(filepath.Dir(executable), vars.DefaultWorkDir)
}

func Test_parseOptions(t *testing.T) {
	dataDir := setupDataDir(t)
	cases := []struct {
		name         string
		env          map[string]string
		args         []string
		wantWorkDir  string
		wantHost     string
		wantPort     int
		wantProxies  []string
		wantBasePath string
		wantErr      error
		wantMsg      string
	}{
		{name: "defaults", wantWorkDir: dataDir, wantHost: "127.0.0.1", wantPort: 3000},
		{
			name: "environment",
			env: map[string]string{
				vars.WorkDir: "/env/work", vars.Host: "0.0.0.0", vars.Port: "8080",
			},
			wantWorkDir: "/env/work", wantHost: "0.0.0.0", wantPort: 8080,
		},
		{
			name: "flags over environment",
			env: map[string]string{
				vars.WorkDir: "/env/work", vars.Host: "0.0.0.0", vars.Port: "8080",
			},
			args:        []string{"-workdir", "/flag/work", "-host", "::1", "-port", "9000"},
			wantWorkDir: "/flag/work", wantHost: "::1", wantPort: 9000,
		},
		{
			name:        "trusted proxies from environment",
			env:         map[string]string{vars.TrustedProxy: "10.0.0.1, 172.20.0.0/24,,"},
			wantWorkDir: dataDir, wantHost: "127.0.0.1", wantPort: 3000,
			wantProxies: []string{"10.0.0.1", "172.20.0.0/24"},
		},
		{
			name:        "trusted proxies flag over environment",
			env:         map[string]string{vars.TrustedProxy: "10.0.0.1"},
			args:        []string{"-trusted-proxy", "192.168.0.0/16"},
			wantWorkDir: dataDir, wantHost: "127.0.0.1", wantPort: 3000,
			wantProxies: []string{"192.168.0.0/16"},
		},
		{name: "base path from environment", env: map[string]string{vars.BasePath: "/env"}, wantWorkDir: dataDir, wantHost: "127.0.0.1", wantPort: 3000, wantBasePath: "/env"},
		{name: "base path flag over environment", env: map[string]string{vars.BasePath: "/env"}, args: []string{"-base-path", "/flag"}, wantWorkDir: dataDir, wantHost: "127.0.0.1", wantPort: 3000, wantBasePath: "/flag"},
		{name: "port is not a number", env: map[string]string{vars.Port: "abc"}, wantMsg: "PORT"},
		{name: "port out of range", env: map[string]string{vars.Port: "70000"}, wantMsg: "PORT"},
		{name: "unknown flag", args: []string{"-bogus"}, wantErr: errUsage},
		{name: "extra argument", args: []string{"extra"}, wantErr: errUsage},
		{name: "help", args: []string{"-h"}, wantErr: flag.ErrHelp},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, c.env)

			options, err := parseOptions(c.args, io.Discard)

			switch {
			case c.wantErr != nil:
				assert.ErrorIs(t, err, c.wantErr)
			case c.wantMsg != "":
				assert.ErrorContains(t, err, c.wantMsg)
			default:
				require.NoError(t, err)
				assert.Equal(t, c.wantWorkDir, options.WorkDir)
				assert.Equal(t, c.wantHost, options.Host)
				assert.Equal(t, c.wantPort, options.Port)
				assert.Equal(t, c.wantProxies, options.TrustedProxies)
				assert.Equal(t, c.wantBasePath, options.BasePath)
			}
		})
	}
}

func Test_parseGenOptions(t *testing.T) {
	cases := []struct {
		name         string
		env          map[string]string
		args         []string
		wantBasePath string
		wantErr      error
	}{
		{name: "port is not a gen flag", args: []string{"-port", "3000"}, wantErr: errUsage},
		{name: "host is not a gen flag", args: []string{"-host", "0.0.0.0"}, wantErr: errUsage},
		{name: "auth provider is not a gen flag", args: []string{"-auth-provider", "pocketid"}, wantErr: errUsage},
		{name: "auth demo is not a gen flag", args: []string{"-auth-demo"}, wantErr: errUsage},
		{name: "workdir is a gen flag", args: []string{"-workdir", t.TempDir()}},
		{name: "base path from environment", env: map[string]string{vars.BasePath: "/env"}, wantBasePath: "/env"},
		{name: "base path flag over environment", env: map[string]string{vars.BasePath: "/env"}, args: []string{"-base-path", "/flag"}, wantBasePath: "/flag"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, c.env)

			options, _, err := parseGenOptions(c.args, io.Discard)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantBasePath, options.BasePath)
		})
	}
}
