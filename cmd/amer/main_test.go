package main

import (
	"bytes"
	"flag"
	"io"
	"log/slog"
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
		{name: "gen", args: []string{"gen"}, wantCommand: commandGen},
		{name: "archives", args: []string{"archives"}, wantCommand: commandArchives},
		{name: "restore", args: []string{"restore"}, wantCommand: commandRestore},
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
		{name: "gen has no port", args: []string{"gen", "-port", "3000"}, wantExit: exitUsage},
		{name: "serve help", args: []string{"serve", "-h"}, wantExit: 0},
		{name: "top help", args: []string{"-h"}, wantExit: 0},
		{name: "invalid log level", args: []string{"serve"}, env: map[string]string{logLevelEnv: "loud"}, wantExit: exitFailure, wantMsg: "LOG_LEVEL"},
		{name: "invalid port", args: []string{"serve"}, env: map[string]string{portEnv: "abc"}, wantExit: exitFailure, wantMsg: "PORT"},
		{name: "gen without a database", args: []string{"gen", "-workdir", "data"}, wantExit: exitFailure, wantMsg: "no database"},
		{name: "archives with an argument", args: []string{"archives", "extra"}, wantExit: exitUsage},
		{name: "restore without archive", args: []string{"restore"}, wantExit: exitUsage},
		{name: "restore with two archives", args: []string{"restore", "a", "b"}, wantExit: exitUsage},
		{name: "archives lists nothing", args: []string{"archives", "-workdir", "data"}},
		{name: "restore an unknown archive", args: []string{"restore", "-workdir", "data", "missing"}, wantExit: exitFailure},
		{name: "a bad archive hour", args: []string{"serve", "-archive-at", "25:00"}, wantExit: exitFailure, wantMsg: "archives"},
		{name: "a bad archive hour of the environment", args: []string{"archives", "-workdir", "data"},
			env: map[string]string{"ARCHIVE_AT": "25:00"}, wantExit: exitFailure, wantMsg: "archives"},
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
