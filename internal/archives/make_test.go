package archives

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/files"
)

type failingContents struct {
	*files.Dir
	err error
}

func (c failingContents) Open(string) (io.ReadSeekCloser, error) {
	return nil, c.err
}

func failingSnapshot(err error) func(context.Context, string) error {
	return func(context.Context, string) error { return err }
}

func Test_Archives_Make(t *testing.T) {
	boom := errors.New("the disk is gone")
	cases := []struct {
		name        string
		cancel      bool
		gone        bool
		snapshotErr error
		contentErr  error
		wantErr     error
	}{
		{name: "a store with two files"},
		{name: "a content gone from the disk is left out and listed", gone: true},
		{name: "a cancelled context", cancel: true, wantErr: context.Canceled},
		{name: "a failing snapshot", snapshotErr: boom, wantErr: boom},
		{name: "a content that cannot be read", contentErr: boom, wantErr: boom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, dir)
			contents := setupFiles(t, dir)
			kept := setupFile(t, s, contents, "a.txt", "content a")
			gone := setupFile(t, s, contents, "b.txt", "content b")
			if c.gone {
				require.NoError(t, os.Remove(filepath.Join(dir, files.Directory, gone)))
			}
			source := setupSource(s, contents)
			if c.snapshotErr != nil {
				source.Snapshot = failingSnapshot(c.snapshotErr)
			}
			if c.contentErr != nil {
				source.Contents = failingContents{Dir: contents, err: c.contentErr}
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if c.cancel {
				cancel()
			}
			a := setupArchives(t, dir, nil)

			name, err := a.Make(ctx, Asked, source, nil)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				assert.Empty(t, archivesOf(t, dir))
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{name}, archivesOf(t, dir))
			info, err := os.Stat(filepath.Join(dir, directory, name))
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
			info, err = os.Stat(filepath.Join(dir, directory))
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())

			entries := readEntries(t, filepath.Join(dir, directory, name))
			require.GreaterOrEqual(t, len(entries), 2)
			assert.Equal(t, manifestEntry, entries[0].name)
			assert.Equal(t, uint16(zip.Deflate), entries[0].method)
			assert.Equal(t, databaseEntry, entries[1].name)
			assert.Equal(t, uint16(zip.Deflate), entries[1].method)
			var written manifest
			require.NoError(t, json.Unmarshal(entries[0].data, &written))
			digest := sha256.Sum256(entries[1].data)
			assert.Equal(t, hex.EncodeToString(digest[:]), written.DatabaseDigest)
			assert.Equal(t, int64(len(entries[1].data)), written.DatabaseBytes)
			assert.Equal(t, Asked, written.Reason)

			wantContents := []string{kept}
			wantMissing := []string(nil)
			if c.gone {
				wantMissing = []string{gone}
			} else {
				wantContents = append(wantContents, gone)
			}
			assert.Equal(t, wantMissing, written.Missing)
			var contentNames []string
			for _, e := range entries[2:] {
				assert.Equal(t, uint16(zip.Store), e.method)
				contentNames = append(contentNames, filepath.Base(e.name))
			}
			assert.ElementsMatch(t, wantContents, contentNames)
		})
	}
}

func Test_Archives_Make_twice(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, dir)
	a := setupArchives(t, dir, nil)
	contents := setupFiles(t, dir)

	first := setupMade(t, a, s, contents, Night)
	second := setupMade(t, a, s, contents, Night)

	assert.NotEqual(t, first, second)
	assert.ElementsMatch(t, []string{first, second}, archivesOf(t, dir))
}

func Test_Archives_Make_leftover(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, dir)
	a := setupArchives(t, dir, nil)
	leftover := filepath.Join(dir, directory, temporaryPrefix+"leftover")
	require.NoError(t, os.WriteFile(leftover, []byte("cut short"), 0o600))

	name := setupMade(t, a, s, setupFiles(t, dir), Asked)

	assert.Equal(t, []string{name}, archivesOf(t, dir))
	listing, err := a.List(t.Context())
	require.NoError(t, err)
	require.Len(t, listing.Archives, 1)
	assert.Equal(t, name, listing.Archives[0].Name)
}

func Test_Archives_freeName(t *testing.T) {
	madeAt := time.Date(2026, time.December, 29, 3, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		taken []Name
		want  string
	}{
		{name: "a free second", want: "20261229T030000Z-night.zip"},
		{name: "the first taken", taken: []Name{{MadeAt: madeAt, Reason: Night}}, want: "20261229T030000Z-night-2.zip"},
		{name: "the first and the second taken", taken: []Name{
			{MadeAt: madeAt, Reason: Night},
			{MadeAt: madeAt, Reason: Night, Rank: 2},
		}, want: "20261229T030000Z-night-3.zip"},
		{name: "another reason is no clash", taken: []Name{{MadeAt: madeAt, Reason: Asked}}, want: "20261229T030000Z-night.zip"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			a := setupArchives(t, dir, nil)
			for _, taken := range c.taken {
				require.NoError(t, os.WriteFile(filepath.Join(dir, directory, taken.String()), nil, 0o600))
			}

			got, err := a.freeName(Night, madeAt)

			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}
