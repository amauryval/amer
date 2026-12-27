package main

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

func Test_run_gen(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		absent  bool
		wantErr bool
	}{
		{name: "the client is written"},
		{name: "no database leaves the former client", absent: true, wantErr: true},
		{name: "a flag of serve is refused", args: []string{"-port", "3000"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupDefaultLogger(t)
			setupEnv(t, nil)
			t.Chdir(t.TempDir())
			if !c.absent {
				s, err := store.Open(t.Context(), store.Options{Dir: "data"})
				require.NoError(t, err)
				require.NoError(t, s.Close())
			}
			require.NoError(t, os.WriteFile("client.ts", []byte("former"), 0o644))

			err := run(append([]string{"gen", "-workdir", "data", "-out", "client.ts"}, c.args...), io.Discard)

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
