package main

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	vars "github.com/amauryval/amer/internal/env"
)

const (
	migrationsDir  = "migrations"
	migrationFile  = "a.sql"
	migrationText  = "CREATE TABLE a (id TEXT)"
	missingMigrDir = "missing"
)

func setupMigrationsDir(t *testing.T) {
	t.Helper()
	require.NoError(t, os.Mkdir(migrationsDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(migrationsDir, migrationFile), []byte(migrationText), 0o600))
}

func Test_parseOptions_migrations(t *testing.T) {
	parsers := []struct {
		name  string
		parse func(args []string) (amer.Options, error)
	}{
		{name: "serve", parse: func(args []string) (amer.Options, error) {
			return parseOptions(args, io.Discard)
		}},
		{name: "restore", parse: func(args []string) (amer.Options, error) {
			options, _, err := parseArchiveOptions(commandRestore, append(args, "archive"), 1, io.Discard)
			return options, err
		}},
	}
	cases := []struct {
		name        string
		present     bool
		args        []string
		env         map[string]string
		wantErr     error
		wantErrText string
		wantReads   bool
		wantWritten string
	}{
		{name: "directory from the flag", present: true, args: []string{"-migrations", migrationsDir}, wantReads: true},
		{name: "directory from the environment", present: true, env: map[string]string{vars.MigrationsDir: migrationsDir}, wantReads: true},
		{name: "no directory"},
		{name: "missing directory", args: []string{"-migrations", missingMigrDir}, wantErr: errUsage},
		{name: "written to the directory", present: true, args: []string{"-migrations", migrationsDir, "-write-migrations"}, wantWritten: migrationsDir},
		{name: "written from the environment", present: true, env: map[string]string{vars.MigrationsDir: migrationsDir, vars.WriteMigrations: "true"}, wantWritten: migrationsDir},
		{name: "written without a directory", args: []string{"-write-migrations"}, wantErr: errUsage},
		{name: "written to a missing directory", args: []string{"-migrations", missingMigrDir, "-write-migrations"}, wantWritten: missingMigrDir},
		{name: "written value not a boolean", env: map[string]string{vars.WriteMigrations: "yes"}, wantErrText: vars.WriteMigrations},
	}
	for _, p := range parsers {
		for _, c := range cases {
			t.Run(p.name+" "+c.name, func(t *testing.T) {
				t.Chdir(t.TempDir())
				if c.present {
					setupMigrationsDir(t)
				}
				setupEnv(t, c.env)

				options, err := p.parse(c.args)

				if c.wantErr != nil {
					assert.ErrorIs(t, err, c.wantErr)
					return
				}
				if c.wantErrText != "" {
					assert.ErrorContains(t, err, c.wantErrText)
					return
				}
				require.NoError(t, err)
				assert.Equal(t, c.wantWritten, options.WriteMigrations)
				if !c.wantReads {
					assert.Nil(t, options.Migrations)
					return
				}
				require.NotNil(t, options.Migrations)
				content, err := fs.ReadFile(options.Migrations, migrationFile)
				require.NoError(t, err)
				assert.Equal(t, migrationText, string(content))
			})
		}
	}
}
