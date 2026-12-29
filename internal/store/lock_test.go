package store

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_LockDir(t *testing.T) {
	cases := []struct {
		name    string
		open    bool
		fresh   bool
		wantErr error
	}{
		{name: "a directory with a store open", open: true, wantErr: ErrLocked},
		{name: "a directory free"},
		{name: "a directory not yet created", fresh: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.fresh {
				dir = filepath.Join(dir, "work")
			}
			if c.open {
				setupStore(t, setupOptions(dir, setupItemsSeries()))
			}

			release, err := LockDir(t.Context(), dir)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			require.NoError(t, release())
			again, err := LockDir(t.Context(), dir)
			require.NoError(t, err)
			assert.NoError(t, again())
		})
	}
}
