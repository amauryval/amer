package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_run_gen(t *testing.T) {
	cases := []struct {
		name    string
		script  string
		args    []string
		absent  bool
		wantErr bool
	}{
		{name: "the client is written", script: "/* amer {} */"},
		{name: "a migration that fails leaves the former client", script: "nonsense", wantErr: true},
		{name: "no migrations directory leaves the former client", absent: true, wantErr: true},
		{name: "workdir is not a gen flag", script: "/* amer {} */", args: []string{"-workdir", "x"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupDefaultLogger(t)
			setupEnv(t, nil)
			t.Chdir(t.TempDir())
			if !c.absent {
				require.NoError(t, os.Mkdir("migrations", 0o755))
				require.NoError(t, os.WriteFile(filepath.Join("migrations", "0001_a.sql"), []byte(c.script), 0o644))
			}
			require.NoError(t, os.WriteFile("client.ts", []byte("former"), 0o644))

			err := run(append([]string{"gen", "-out", "client.ts"}, c.args...), io.Discard)

			content, readErr := os.ReadFile("client.ts")
			require.NoError(t, readErr)
			if c.wantErr {
				assert.Error(t, err)
				assert.Equal(t, "former", string(content))
				return
			}
			require.NoError(t, err)
			assert.Contains(t, string(content), "export function createClient(")
		})
	}
}
