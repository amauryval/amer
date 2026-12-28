package files

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) {
	return 0, r.err
}

func Test_Dir_Keep(t *testing.T) {
	dir, path := setupDir(t)

	data := keepOf(t, dir, []byte("hello"), "a.txt")

	assert.Equal(t, digestOf([]byte("hello")), data.Digest)
	assert.Equal(t, int64(5), data.Size)
	assert.Equal(t, "text/plain", data.Type)
	reader, err := dir.Open(data.Content)
	require.NoError(t, err)
	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.NoError(t, reader.Close())
	assert.Equal(t, "hello", string(content))
	dirInfo, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm())
	fileInfo, err := os.Stat(filepath.Join(path, data.Content))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), fileInfo.Mode().Perm())
}

func Test_Dir_Keep_refused(t *testing.T) {
	cases := []struct {
		name      string
		reader    io.Reader
		wantErr   error
		wantCause bool
	}{
		{name: "an empty content", reader: bytes.NewReader(nil), wantErr: ErrEmpty},
		{name: "a content cut short", reader: failingReader{&http.MaxBytesError{Limit: 4}}, wantCause: true},
		{name: "a content unreadable", reader: failingReader{errors.New("disk gone")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, path := setupDir(t)

			data, err := dir.Keep(c.reader, "a.txt")

			require.Error(t, err)
			assert.ErrorIs(t, err, ErrContent)
			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
			}
			if c.wantCause {
				var tooLarge *http.MaxBytesError
				assert.ErrorAs(t, err, &tooLarge)
			}
			assert.Empty(t, data.Content)
			entries, err := os.ReadDir(path)
			require.NoError(t, err)
			assert.Empty(t, entries)
		})
	}
}

func Test_Dir_Open(t *testing.T) {
	dir, _ := setupDir(t)
	kept := keepOf(t, dir, []byte("hello"), "a.txt").Content
	cases := []struct {
		name         string
		id           string
		wantNotExist bool
	}{
		{name: "a kept content", id: kept},
		{name: "a path", id: "../x", wantNotExist: true},
		{name: "an uppercase identifier", id: strings.ToUpper(kept), wantNotExist: true},
		{name: "an unknown content", id: unknownID, wantNotExist: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reader, err := dir.Open(c.id)

			if c.wantNotExist {
				assert.ErrorIs(t, err, fs.ErrNotExist)
				return
			}
			require.NoError(t, err)
			assert.NoError(t, reader.Close())
		})
	}
}

func Test_Dir_Remove(t *testing.T) {
	dir, _ := setupDir(t)
	kept := keepOf(t, dir, []byte("hello"), "a.txt").Content
	cases := []struct {
		name         string
		id           string
		wantNotExist bool
	}{
		{name: "a kept content", id: kept},
		{name: "a path", id: "../x", wantNotExist: true},
		{name: "an unknown content", id: unknownID, wantNotExist: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := dir.Remove(c.id)

			if c.wantNotExist {
				assert.ErrorIs(t, err, fs.ErrNotExist)
				return
			}
			require.NoError(t, err)
			_, err = dir.Open(c.id)
			assert.ErrorIs(t, err, fs.ErrNotExist)
		})
	}
}

func Test_Dir_Clean(t *testing.T) {
	cases := []struct {
		name     string
		file     string
		old      bool
		named    bool
		wantKept bool
	}{
		{name: "an unnamed content older than the cutoff", file: unknownID, old: true},
		{name: "a temporary older than the cutoff", file: temporaryPrefix + unknownID, old: true},
		{name: "a named content older than the cutoff", file: unknownID, old: true, named: true, wantKept: true},
		{name: "an unnamed content newer than the cutoff", file: unknownID, wantKept: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, path := setupDir(t)
			written := filepath.Join(path, c.file)
			require.NoError(t, os.WriteFile(written, []byte("x"), 0o600))
			if c.old {
				old := time.Now().Add(-48 * time.Hour)
				require.NoError(t, os.Chtimes(written, old, old))
			}
			named := func() ([]string, error) {
				if c.named {
					return []string{c.file}, nil
				}
				return nil, nil
			}

			err := dir.Clean(time.Now().Add(-24*time.Hour), named)

			require.NoError(t, err)
			_, err = os.Stat(written)
			if c.wantKept {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, fs.ErrNotExist)
			}
		})
	}
}

func Test_Dir_Clean_namedFailure(t *testing.T) {
	dir, path := setupDir(t)
	written := filepath.Join(path, unknownID)
	require.NoError(t, os.WriteFile(written, []byte("x"), 0o600))
	old := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(written, old, old))
	boom := errors.New("the database is gone")

	err := dir.Clean(time.Now().Add(-24*time.Hour), func() ([]string, error) { return nil, boom })

	assert.ErrorIs(t, err, boom)
	_, err = os.Stat(written)
	assert.NoError(t, err)
}
