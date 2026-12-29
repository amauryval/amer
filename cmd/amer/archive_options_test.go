package main

import (
	"flag"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	s3AccessValue = "s3-access-value"
	s3SecretValue = "s3-secret-value"
	archiveKey    = "0123456789abcdef0123456789abcdef"
)

func Test_parseOptions_archives(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		args    []string
		wantAt  string
		wantMsg string
	}{
		{name: "defaults", wantAt: "03:00"},
		{name: "the hour of the environment", env: map[string]string{"ARCHIVE_AT": "02:30"}, wantAt: "02:30"},
		{name: "the flag over the environment", env: map[string]string{"ARCHIVE_AT": "02:30"},
			args: []string{"-archive-at", "04:15"}, wantAt: "04:15"},
		{name: "a bad hour in the environment", env: map[string]string{"ARCHIVE_AT": "25:00"}, wantMsg: "archives"},
		{name: "a key under 32 characters", env: map[string]string{"ARCHIVE_KEY": "short"}, wantMsg: "archives"},
		{name: "an endpoint without bucket", env: map[string]string{
			"ARCHIVE_KEY": archiveKey, "ARCHIVE_S3_ENDPOINT": "http://127.0.0.1:9000",
			"ARCHIVE_S3_ACCESS_KEY": s3AccessValue, "ARCHIVE_S3_SECRET_KEY": s3SecretValue,
		}, wantMsg: "archives"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, c.env)

			options, err := parseOptions(c.args, io.Discard)

			if c.wantMsg != "" {
				require.ErrorContains(t, err, c.wantMsg)
				assert.NotContains(t, err.Error(), s3AccessValue)
				assert.NotContains(t, err.Error(), s3SecretValue)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantAt, options.Archives.At)
		})
	}
}

func Test_parseCommandOptions_archives(t *testing.T) {
	cases := []struct {
		name    string
		command string
		args    []string
		wantArg string
		wantErr error
	}{
		{name: "archives", command: commandArchives},
		{name: "archives with a flag", command: commandArchives, args: []string{"-workdir", "/w"}},
		{name: "archives with an argument", command: commandArchives, args: []string{"extra"}, wantErr: errUsage},
		{name: "restore of an archive", command: commandRestore, args: []string{"a"}, wantArg: "a"},
		{name: "restore with the flag before the archive", command: commandRestore, args: []string{"-workdir", "/w", "a"},
			wantArg: "a"},
		{name: "restore without archive", command: commandRestore, wantErr: errUsage},
		{name: "restore with two archives", command: commandRestore, args: []string{"a", "b"}, wantErr: errUsage},
		{name: "restore with an unknown flag", command: commandRestore, args: []string{"-bogus", "a"}, wantErr: errUsage},
		{name: "restore help", command: commandRestore, args: []string{"-h"}, wantErr: flag.ErrHelp},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, nil)

			_, argument, err := parseCommandOptions(c.command, c.args, io.Discard)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantArg, argument)
		})
	}
}
