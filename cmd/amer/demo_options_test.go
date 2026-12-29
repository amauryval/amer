package main

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	vars "github.com/amauryval/amer/internal/env"
)

func Test_parseOptions_demo(t *testing.T) {
	cases := []struct {
		name        string
		present     bool
		args        []string
		env         map[string]string
		wantDemo    bool
		wantErr     error
		wantErrText string
	}{
		{name: "flag", args: []string{"-demo"}, wantDemo: true},
		{name: "environment", env: map[string]string{vars.Demo: "true"}, wantDemo: true},
		{name: "environment false", env: map[string]string{vars.Demo: "false"}},
		{name: "unset", wantDemo: false},
		{name: "flag over environment", args: []string{"-demo"}, env: map[string]string{vars.Demo: "false"}, wantDemo: true},
		{name: "value not a boolean", env: map[string]string{vars.Demo: "peut"}, wantErrText: vars.Demo},
		{name: "flag with migrations", present: true, args: []string{"-demo", "-migrations", migrationsDir}, wantErr: errUsage},
		{name: "environment with migrations", present: true, args: []string{"-demo"}, env: map[string]string{vars.MigrationsDir: migrationsDir}, wantErr: errUsage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if c.present {
				setupMigrationsDir(t)
			}
			setupEnv(t, c.env)

			options, err := parseOptions(c.args, io.Discard)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			if c.wantErrText != "" {
				assert.ErrorContains(t, err, c.wantErrText)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantDemo, options.Demo)
		})
	}
}

func Test_parseOtherCommands_demo(t *testing.T) {
	parsers := []struct {
		name  string
		parse func(args []string) error
	}{
		{name: "gen", parse: func(args []string) error {
			_, _, err := parseGenOptions(args, io.Discard)
			return err
		}},
		{name: "archives", parse: func(args []string) error {
			_, _, err := parseArchiveOptions(commandArchives, args, 0, io.Discard)
			return err
		}},
		{name: "restore", parse: func(args []string) error {
			_, _, err := parseArchiveOptions(commandRestore, append(args, "archive"), 1, io.Discard)
			return err
		}},
	}
	for _, p := range parsers {
		t.Run(p.name+" refuses the flag", func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, nil)

			assert.ErrorIs(t, p.parse([]string{"-demo"}), errUsage)
		})
		t.Run(p.name+" ignores the environment", func(t *testing.T) {
			t.Chdir(t.TempDir())
			setupEnv(t, map[string]string{vars.Demo: "peut"})

			assert.NoError(t, p.parse(nil))
		})
	}
}
