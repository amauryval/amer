package files

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Dir_Hold(t *testing.T) {
	dir, path := setupDir(t)
	kept := keepOf(t, dir, []byte("hello"), "a.txt").Content
	old := filepath.Join(path, unknownID)
	require.NoError(t, os.WriteFile(old, []byte("x"), 0o600))
	aged := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(old, aged, aged))
	cutoff := time.Now().Add(-24 * time.Hour)
	noneNamed := func() ([]string, error) { return nil, nil }

	release := dir.Hold()
	assert.NoError(t, dir.Remove(kept))
	assert.NoError(t, dir.Clean(cutoff, noneNamed))
	reader, err := dir.Open(kept)
	require.NoError(t, err)
	assert.NoError(t, reader.Close())
	_, err = os.Stat(old)
	assert.NoError(t, err)
	release()

	assert.NoError(t, dir.Remove(kept))
	_, err = dir.Open(kept)
	assert.ErrorIs(t, err, fs.ErrNotExist)
	assert.NoError(t, dir.Clean(cutoff, noneNamed))
	_, err = os.Stat(old)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}
