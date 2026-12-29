package main

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	vars "github.com/amauryval/amer/internal/env"
)

const frontIndex = "<html>front</html>"

func setupFrontDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "index.html"), []byte(frontIndex), 0o600))
	return dir
}

func setupEscapingFront(t *testing.T) string {
	t.Helper()
	dir := setupFrontDir(t)
	outside := filepath.Join(t.TempDir(), "secret.txt")
	require.NoError(t, os.WriteFile(outside, []byte("secret"), 0o600))
	require.NoError(t, os.Symlink(outside, filepath.Join(dir, "escape.txt")))
	return dir
}

func setupMissingDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "missing")
}

func Test_parseOptions_front(t *testing.T) {
	cases := []struct {
		name        string
		dir         func(t *testing.T) string
		flag        bool
		wantNil     bool
		wantErr     bool
		file        string
		wantReadErr bool
	}{
		{name: "directory from the flag", dir: setupFrontDir, flag: true, file: "index.html"},
		{name: "directory from the environment", dir: setupFrontDir, file: "index.html"},
		{name: "no directory", wantNil: true},
		{name: "missing directory", dir: setupMissingDir, wantErr: true},
		{name: "symbolic link leading outside", dir: setupEscapingFront, file: "escape.txt", wantReadErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			var dir string
			if c.dir != nil {
				dir = c.dir(t)
			}
			env := map[string]string{}
			var args []string
			if c.flag {
				args = []string{"-front", dir}
			} else {
				env[vars.FrontDir] = dir
			}
			setupEnv(t, env)

			options, err := parseOptions(args, io.Discard)

			if c.wantErr {
				assert.ErrorContains(t, err, dir)
				return
			}
			require.NoError(t, err)
			if c.wantNil {
				assert.Nil(t, options.Front)
				return
			}
			require.NotNil(t, options.Front)
			content, err := fs.ReadFile(options.Front, c.file)
			if c.wantReadErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, frontIndex, string(content))
		})
	}
}

func Test_parseOtherOptions_refuseServeFlags(t *testing.T) {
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
			_, _, err := parseArchiveOptions(commandRestore, args, 1, io.Discard)
			return err
		}},
	}
	flags := []struct {
		name string
		args []string
	}{
		{name: "front", args: []string{"-front", "/somewhere"}},
		{name: "trusted proxy", args: []string{"-trusted-proxy", "10.0.0.1"}},
	}
	for _, p := range parsers {
		for _, f := range flags {
			t.Run(p.name+" refuses "+f.name, func(t *testing.T) {
				t.Chdir(t.TempDir())
				setupEnv(t, nil)

				assert.ErrorIs(t, p.parse(f.args), errUsage)
			})
		}
	}
}
