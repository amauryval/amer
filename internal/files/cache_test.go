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

func cacheOf(path string) string {
	return filepath.Join(filepath.Dir(path), CacheDirectory)
}

func writeAged(t *testing.T, name string, old bool) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o700))
	require.NoError(t, os.WriteFile(name, []byte("x"), 0o600))
	if old {
		aged := time.Now().Add(-48 * time.Hour)
		require.NoError(t, os.Chtimes(name, aged, aged))
	}
}

func assertPresence(t *testing.T, name string, wantKept bool) {
	t.Helper()
	_, err := os.Stat(name)
	if wantKept {
		assert.NoError(t, err)
		return
	}
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func Test_Dir_Reduce_cacheDirectory(t *testing.T) {
	dir, path := setupDir(t)
	data := keepOf(t, dir, setupJPEG(t, setupQuadrants(1200, 900)), "a.jpg")

	reduced, made := reduceOf(t, dir, data.Content, 512)

	require.True(t, made)
	assert.NoError(t, reduced.CacheFailure)
	info, err := os.Stat(cacheOf(path))
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
	_, err = os.Stat(dir.cachePath(data.Content, 512))
	assert.NoError(t, err)
}

func Test_Dir_Reduce_cache(t *testing.T) {
	cases := []struct {
		name      string
		alter     func(t *testing.T, entry string)
		wantWidth int
	}{
		{
			name: "an entry kept",
			alter: func(t *testing.T, entry string) {
				require.NoError(t, os.WriteFile(entry, setupJPEG(t, setupQuadrants(300, 200)), 0o600))
			},
			wantWidth: 300,
		},
		{
			name: "a garbage entry",
			alter: func(t *testing.T, entry string) {
				require.NoError(t, os.WriteFile(entry, []byte("garbage"), 0o600))
			},
			wantWidth: 512,
		},
		{
			name: "an empty entry",
			alter: func(t *testing.T, entry string) {
				require.NoError(t, os.WriteFile(entry, nil, 0o600))
			},
			wantWidth: 512,
		},
		{
			name: "a cache deleted",
			alter: func(t *testing.T, entry string) {
				require.NoError(t, os.RemoveAll(filepath.Dir(entry)))
			},
			wantWidth: 512,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, _ := setupDir(t)
			data := keepOf(t, dir, setupJPEG(t, setupQuadrants(1200, 900)), "a.jpg")
			first, made := reduceOf(t, dir, data.Content, 512)
			require.True(t, made)
			require.NoError(t, first.CacheFailure)
			c.alter(t, dir.cachePath(data.Content, 512))

			reduced, made := reduceOf(t, dir, data.Content, 512)

			require.True(t, made)
			assert.NoError(t, reduced.CacheFailure)
			assert.Equal(t, c.wantWidth, decodedOf(t, reduced).Bounds().Dx())
		})
	}
}

func Test_Dir_Reduce_cacheFailure(t *testing.T) {
	dir, path := setupDir(t)
	require.NoError(t, os.WriteFile(cacheOf(path), []byte("x"), 0o600))

	reduced, made := setupReduce(t, dir, setupJPEG(t, setupQuadrants(1200, 900)), "a.jpg", 512)

	require.True(t, made)
	assert.Error(t, reduced.CacheFailure)
	assert.Equal(t, 512, decodedOf(t, reduced).Bounds().Dx())
}

func Test_Dir_Clean_cache(t *testing.T) {
	const entry = unknownID + "-512"
	cases := []struct {
		name     string
		file     string
		cached   string
		old      bool
		named    bool
		wantKept bool
	}{
		{name: "a reduced image of a content removed in the same pass", file: unknownID, cached: entry, old: true},
		{name: "a reduced image of a content no longer there", cached: entry},
		{name: "a reduced image of a content named", file: unknownID, cached: entry, old: true, named: true, wantKept: true},
		{name: "a reduced image of a content newer than the cutoff", file: unknownID, cached: entry, wantKept: true},
		{name: "an old temporary of the cache", cached: temporaryPrefix + unknownID, old: true},
		{name: "a recent temporary of the cache", cached: temporaryPrefix + unknownID, wantKept: true},
		{name: "no cache directory"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, path := setupDir(t)
			if c.file != "" {
				writeAged(t, filepath.Join(path, c.file), c.old)
			}
			if c.cached != "" {
				writeAged(t, filepath.Join(cacheOf(path), c.cached), c.old)
			}
			named := func() ([]string, error) {
				if c.named {
					return []string{c.file}, nil
				}
				return nil, nil
			}

			err := dir.Clean(time.Now().Add(-24*time.Hour), named)

			require.NoError(t, err)
			if c.file != "" {
				assertPresence(t, filepath.Join(path, c.file), c.wantKept)
			}
			if c.cached != "" {
				assertPresence(t, filepath.Join(cacheOf(path), c.cached), c.wantKept)
			}
		})
	}
}
