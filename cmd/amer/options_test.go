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
)

var archiveEnvKeys = []string{
	"ARCHIVE_AT", "ARCHIVE_KEY", "ARCHIVE_S3_ENDPOINT", "ARCHIVE_S3_BUCKET", "ARCHIVE_S3_REGION",
	"ARCHIVE_S3_PREFIX", "ARCHIVE_S3_ACCESS_KEY", "ARCHIVE_S3_SECRET_KEY",
}

func setupEnv(t *testing.T, env map[string]string) {
	t.Helper()
	keys := append([]string{
		workDirEnv, hostEnv, portEnv, maxFileSizeEnv, logLevelEnv,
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

	return filepath.Join(filepath.Dir(executable), defaultWorkDir)
}

func Test_parseOptions(t *testing.T) {
	dataDir := setupDataDir(t)
	cases := []struct {
		name        string
		env         map[string]string
		args        []string
		wantWorkDir string
		wantHost    string
		wantPort    int
		wantMaxSize int
		wantErr     error
		wantMsg     string
	}{
		{name: "defaults", wantWorkDir: dataDir, wantHost: "127.0.0.1", wantPort: 3000, wantMaxSize: 50},
		{
			name: "environment",
			env: map[string]string{
				workDirEnv: "/env/work", hostEnv: "0.0.0.0", portEnv: "8080", maxFileSizeEnv: "20",
			},
			wantWorkDir: "/env/work", wantHost: "0.0.0.0", wantPort: 8080, wantMaxSize: 20,
		},
		{
			name: "flags over environment",
			env: map[string]string{
				workDirEnv: "/env/work", hostEnv: "0.0.0.0", portEnv: "8080", maxFileSizeEnv: "20",
			},
			args:        []string{"-workdir", "/flag/work", "-host", "::1", "-port", "9000", "-max-file-size", "5"},
			wantWorkDir: "/flag/work", wantHost: "::1", wantPort: 9000, wantMaxSize: 5,
		},
		{name: "port is not a number", env: map[string]string{portEnv: "abc"}, wantMsg: "PORT"},
		{name: "port out of range", env: map[string]string{portEnv: "70000"}, wantMsg: "PORT"},
		{name: "max file size is not a number", env: map[string]string{maxFileSizeEnv: "abc"}, wantMsg: "MAX_FILE_SIZE"},
		{name: "max file size is 0", env: map[string]string{maxFileSizeEnv: "0"}, wantMsg: "MAX_FILE_SIZE"},
		{name: "max file size is negative", env: map[string]string{maxFileSizeEnv: "-3"}, wantMsg: "MAX_FILE_SIZE"},
		{name: "max file size flag is 0", args: []string{"-max-file-size", "0"}, wantErr: errUsage},
		{name: "max file size flag is negative", args: []string{"-max-file-size", "-3"}, wantErr: errUsage},
		{name: "max file size flag is not a number", args: []string{"-max-file-size", "abc"}, wantErr: errUsage},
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
				assert.Equal(t, c.wantMaxSize, options.MaxFileSize)
			}
		})
	}
}

func Test_parseGenOptions(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{name: "port is not a gen flag", args: []string{"-port", "3000"}, wantErr: errUsage},
		{name: "host is not a gen flag", args: []string{"-host", "0.0.0.0"}, wantErr: errUsage},
		{name: "auth provider is not a gen flag", args: []string{"-auth-provider", "pocketid"}, wantErr: errUsage},
		{name: "auth demo is not a gen flag", args: []string{"-auth-demo"}, wantErr: errUsage},
		{name: "max file size is not a gen flag", args: []string{"-max-file-size", "5"}, wantErr: errUsage},
		{name: "workdir is a gen flag", args: []string{"-workdir", t.TempDir()}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, nil)

			_, _, err := parseGenOptions(c.args, io.Discard)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
