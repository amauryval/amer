package main

import (
	"bytes"
	"flag"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
)

func setupEnv(t *testing.T, env map[string]string) {
	t.Helper()
	keys := []string{
		workDirEnv, migrationsEnv, hostEnv, portEnv, logLevelEnv,
		auth.ProviderEnv, auth.IssuerEnv, auth.AudienceEnv, auth.AdminRoleEnv, auth.RedirectURLEnv,
		auth.ClientSecretEnv, auth.CookieSecretEnv, auth.CookieSecretFileEnv, auth.DemoEnv,
	}
	for _, key := range keys {
		t.Setenv(key, env[key])
	}
}

func setupDataDir(t *testing.T) string {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)

	return filepath.Join(filepath.Dir(executable), defaultWorkDir)
}

func setupMigrationsDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "migrations")
	require.NoError(t, os.Mkdir(dir, 0o755))

	return dir
}

func Test_parseOptions(t *testing.T) {
	dataDir := setupDataDir(t)
	migrations := setupMigrationsDir(t)
	cases := []struct {
		name        string
		env         map[string]string
		args        []string
		wantWorkDir string
		wantHost    string
		wantPort    int
		wantErr     error
		wantMsg     string
	}{
		{name: "defaults", wantWorkDir: dataDir, wantHost: "127.0.0.1", wantPort: 3000},
		{
			name: "environment",
			env: map[string]string{
				workDirEnv: "/env/work", migrationsEnv: migrations, hostEnv: "0.0.0.0", portEnv: "8080",
			},
			wantWorkDir: "/env/work", wantHost: "0.0.0.0", wantPort: 8080,
		},
		{
			name: "flags over environment",
			env: map[string]string{
				workDirEnv: "/env/work", migrationsEnv: "/nonexistent", hostEnv: "0.0.0.0", portEnv: "8080",
			},
			args:        []string{"-workdir", "/flag/work", "-migrations", migrations, "-host", "::1", "-port", "9000"},
			wantWorkDir: "/flag/work", wantHost: "::1", wantPort: 9000,
		},
		{name: "port is not a number", env: map[string]string{portEnv: "abc"}, wantMsg: "PORT"},
		{name: "port out of range", env: map[string]string{portEnv: "70000"}, wantMsg: "PORT"},
		{name: "unknown flag", args: []string{"-bogus"}, wantErr: errUsage},
		{name: "extra argument", args: []string{"extra"}, wantErr: errUsage},
		{name: "help", args: []string{"-h"}, wantErr: flag.ErrHelp},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, c.env)

			options, err := parseOptions(commandServe, c.args, io.Discard)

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
			}
		})
	}
}

func Test_parseOptions_migrate(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{name: "port is not a migrate flag", args: []string{"-port", "3000"}, wantErr: errUsage},
		{name: "host is not a migrate flag", args: []string{"-host", "0.0.0.0"}, wantErr: errUsage},
		{name: "auth provider is not a migrate flag", args: []string{"-auth-provider", "pocketid"}, wantErr: errUsage},
		{name: "auth demo is not a migrate flag", args: []string{"-auth-demo"}, wantErr: errUsage},
		{name: "workdir is a migrate flag", args: []string{"-workdir", t.TempDir()}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, nil)

			_, err := parseOptions(commandMigrate, c.args, io.Discard)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func Test_parseOptions_migrations(t *testing.T) {
	namedDir := setupMigrationsDir(t)
	namedFile := filepath.Join(t.TempDir(), "migrations")
	require.NoError(t, os.WriteFile(namedFile, nil, 0o644))
	cases := []struct {
		name    string
		env     map[string]string
		args    []string
		prepare func(t *testing.T)
		wantDir string
		wantMsg string
	}{
		{name: "default directory absent", wantDir: "migrations"},
		{name: "default directory present", prepare: func(t *testing.T) {
			require.NoError(t, os.Mkdir("migrations", 0o755))
		}, wantDir: "migrations"},
		{name: "default is a file, not a directory", prepare: func(t *testing.T) {
			require.NoError(t, os.WriteFile("migrations", nil, 0o644))
		}, wantMsg: "not a directory"},
		{name: "named directory", args: []string{"-migrations", namedDir}, wantDir: namedDir},
		{name: "named by environment", env: map[string]string{migrationsEnv: namedDir}, wantDir: namedDir},
		{name: "named directory absent", args: []string{"-migrations", "absent"}, wantDir: "absent"},
		{name: "named file, not a directory", args: []string{"-migrations", namedFile}, wantMsg: "not a directory"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if c.prepare != nil {
				c.prepare(t)
			}
			setupEnv(t, c.env)

			options, err := parseOptions(commandServe, c.args, io.Discard)

			if c.wantMsg != "" {
				assert.ErrorContains(t, err, c.wantMsg)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantDir, options.MigrationsDir)
			assert.Nil(t, options.Migrations)
		})
	}
}

func Test_migrationsDirectory_warning(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantWarn bool
	}{
		{name: "a named absent directory is warned", args: []string{"-migrations", "absent"}, wantWarn: true},
		{name: "the default absent directory is not", wantWarn: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupDefaultLogger(t)
			var logs bytes.Buffer
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
			t.Chdir(t.TempDir())
			setupEnv(t, nil)

			_, err := parseOptions(commandServe, c.args, io.Discard)

			require.NoError(t, err)
			assert.Equal(t, c.wantWarn, strings.Contains(logs.String(), "No migrations directory yet"))
		})
	}
}
