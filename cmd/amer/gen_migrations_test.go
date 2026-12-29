package main

import (
	"io"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	vars "github.com/amauryval/amer/internal/env"
)

func Test_parseGenOptions_migrations(t *testing.T) {
	cases := []struct {
		name      string
		present   bool
		args      []string
		env       map[string]string
		wantErr   error
		wantReads bool
	}{
		{name: "directory from the flag", present: true, args: []string{"-migrations", migrationsDir}, wantReads: true},
		{name: "directory from the environment", present: true, env: map[string]string{vars.MigrationsDir: migrationsDir}, wantReads: true},
		{name: "flag over a missing environment directory", present: true, args: []string{"-migrations", migrationsDir},
			env: map[string]string{vars.MigrationsDir: missingMigrDir}, wantReads: true},
		{name: "no directory"},
		{name: "missing directory", args: []string{"-migrations", missingMigrDir}, wantErr: errUsage},
		{name: "missing environment directory", env: map[string]string{vars.MigrationsDir: missingMigrDir}, wantErr: errUsage},
		{name: "write-migrations unknown", present: true, args: []string{"-migrations", migrationsDir, "-write-migrations"}, wantErr: errUsage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if c.present {
				setupMigrationsDir(t)
			}
			setupEnv(t, c.env)

			options, _, err := parseGenOptions(c.args, io.Discard)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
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
