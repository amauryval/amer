package main

import (
	"bytes"
	"flag"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupDefaultLogger(t *testing.T) {
	t.Helper()
	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })
}

func Test_parseCommand(t *testing.T) {
	cases := []struct {
		name        string
		args        []string
		wantCommand string
		wantErr     error
		wantUsage   bool
	}{
		{name: "serve", args: []string{"serve"}, wantCommand: commandServe},
		{name: "migrate", args: []string{"migrate"}, wantCommand: commandMigrate},
		{name: "no command", wantErr: errUsage, wantUsage: true},
		{name: "unknown command", args: []string{"bogus"}, wantErr: errUsage, wantUsage: true},
		{name: "-h", args: []string{"-h"}, wantErr: flag.ErrHelp, wantUsage: true},
		{name: "-help", args: []string{"-help"}, wantErr: flag.ErrHelp, wantUsage: true},
		{name: "--help", args: []string{"--help"}, wantErr: flag.ErrHelp, wantUsage: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var output bytes.Buffer

			command, err := parseCommand(c.args, &output)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, c.wantCommand, command)
			assert.Equal(t, c.wantUsage, bytes.Contains(output.Bytes(), []byte("usage:")))
		})
	}
}

func Test_run(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		env      map[string]string
		wantExit int
		wantMsg  string
	}{
		{name: "no command", wantExit: exitUsage},
		{name: "unknown command", args: []string{"bogus"}, wantExit: exitUsage},
		{name: "unknown flag", args: []string{"serve", "-bogus"}, wantExit: exitUsage},
		{name: "extra argument", args: []string{"serve", "extra"}, wantExit: exitUsage},
		{name: "migrate has no port", args: []string{"migrate", "-port", "3000"}, wantExit: exitUsage},
		{name: "serve help", args: []string{"serve", "-h"}, wantExit: 0},
		{name: "top help", args: []string{"-h"}, wantExit: 0},
		{name: "invalid log level", args: []string{"serve"}, env: map[string]string{logLevelEnv: "loud"}, wantExit: exitFailure, wantMsg: "LOG_LEVEL"},
		{name: "invalid port", args: []string{"serve"}, env: map[string]string{portEnv: "abc"}, wantExit: exitFailure, wantMsg: "PORT"},
		{name: "named migrations absent", args: []string{"migrate", "-migrations", "absent"}, wantExit: exitFailure, wantMsg: "migrations directory"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupDefaultLogger(t)
			t.Chdir(t.TempDir())
			setupEnv(t, c.env)

			err := run(c.args, io.Discard)

			assert.Equal(t, c.wantExit, exitCode(err))
			if c.wantMsg != "" {
				assert.ErrorContains(t, err, c.wantMsg)
			}
		})
	}
}

func Test_run_migrate(t *testing.T) {
	setupDefaultLogger(t)
	t.Chdir(t.TempDir())
	setupEnv(t, nil)
	workDir := t.TempDir()

	require.NoError(t, run([]string{"migrate", "-workdir", workDir}, io.Discard))

	assert.FileExists(t, filepath.Join(workDir, "amer.db"))
}
