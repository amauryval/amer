package archives

import (
	"archive/zip"
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/sealed"
	"github.com/amauryval/amer/internal/store"
)

const otherContentID = "018f0c1e-7a5b-7c3d-9e4f-0a1b2c3d4e5f"

type craft func(testing.TB, string) string

func craftWith(edit func(testing.TB, []entry) []entry) craft {
	return func(tb testing.TB, valid string) string {
		return rewrite(tb, valid, func(entries []entry) []entry { return edit(tb, entries) })
	}
}

func craftManifest(values map[string]any) craft {
	return craftWith(func(tb testing.TB, entries []entry) []entry {
		return editManifest(tb, entries, func(m map[string]any) { maps.Copy(m, values) })
	})
}

func craftRaw(data []byte) craft {
	return func(tb testing.TB, _ string) string {
		path := filepath.Join(tb.TempDir(), "archive.zip")
		require.NoError(tb, os.WriteFile(path, data, 0o600))
		return path
	}
}

func craftSealed(key string) craft {
	return func(tb testing.TB, valid string) string {
		data, err := os.ReadFile(valid)
		require.NoError(tb, err)
		return craftRaw(sealBytes(tb, key, data))(tb, valid)
	}
}

func setupBase(tb testing.TB) (string, string) {
	tb.Helper()
	dir := tb.TempDir()
	s := setupStore(tb, dir, setupComponentSeries())
	contents := setupFiles(tb, dir)
	setupFile(tb, s, contents, "a.txt", "content a")
	name := setupMade(tb, setupArchives(tb, dir, nil), s, contents, Asked)
	require.NoError(tb, s.Close())
	return dir, filepath.Join(dir, directory, name)
}

func readDatabase(tb testing.TB, dir string) []byte {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join(dir, store.DatabaseFile))
	require.NoError(tb, err)
	return data
}

func Test_Archives_Restore_refused(t *testing.T) {
	cases := []struct {
		name       string
		craft      craft
		noKey      bool
		noSeries   bool
		target     string
		cancel     bool
		wantReason string
		wantErr    error
	}{
		{name: "a file that is no zip", craft: craftRaw([]byte("not an archive")), wantReason: Unreadable},
		{
			name: "no manifest at the head",
			craft: craftWith(func(_ testing.TB, entries []entry) []entry {
				return entries[1:]
			}),
			wantReason: Unreadable,
		},
		{name: "a manifest of a newer format", craft: craftManifest(map[string]any{"format": 2}), wantReason: Newer},
		{
			name: "an entry no record names",
			craft: craftWith(func(_ testing.TB, entries []entry) []entry {
				return append(entries, entry{name: contentsFolder + "/" + otherContentID, method: zip.Store, data: []byte("x")})
			}),
			wantReason: Damaged,
		},
		{
			name: "an entry that is no part of an archive",
			craft: craftWith(func(_ testing.TB, entries []entry) []entry {
				return append(entries, entry{name: "notes.txt", method: zip.Store, data: []byte("x")})
			}),
			wantReason: Damaged,
		},
		{name: "a wrong digest", craft: craftManifest(map[string]any{"database_digest": "00"}), wantReason: Damaged},
		{
			name: "a content missing and not declared missing",
			craft: craftWith(func(_ testing.TB, entries []entry) []entry {
				return slices.DeleteFunc(entries, func(e entry) bool {
					return strings.HasPrefix(e.name, contentsFolder+"/")
				})
			}),
			wantReason: Damaged,
		},
		{
			name: "a broken database",
			craft: craftWith(func(tb testing.TB, entries []entry) []entry {
				return replaceDatabase(tb, entries, []byte("not a database"))
			}),
			wantReason: Damaged,
		},
		{name: "sealed with another key", craft: craftSealed(strings.Repeat("y", sealed.MinKey)), wantReason: OtherKey},
		{name: "sealed with no key to open it", craft: craftSealed(testKey), noKey: true, wantReason: OtherKey},
		{name: "a database with a component the series lack", noSeries: true, wantReason: Newer},
		{name: "an unknown name", target: unknownArchive, wantErr: store.ErrNotFound},
		{name: "a cancelled context", cancel: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, valid := setupBase(t)
			key := testKey
			if c.noKey {
				key = ""
			}
			a := setupArchives(t, dir, nil)
			a.key = key
			target := valid
			if c.craft != nil {
				target = c.craft(t, valid)
			}
			if c.target != "" {
				target = c.target
			}
			series := []store.Series{setupComponentSeries()}
			if c.noSeries {
				series = nil
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if c.cancel {
				cancel()
			}
			before := readDatabase(t, dir)

			err := a.Restore(ctx, Restoration{Archive: target,
				Open: store.Options{Series: series, Logger: quiet}, Run: restoreRun()})

			switch {
			case c.wantErr != nil:
				assert.ErrorIs(t, err, c.wantErr)
			case c.wantReason != "":
				var refusal *Refusal
				require.ErrorAs(t, err, &refusal)
				assert.Equal(t, c.wantReason, refusal.Reason)
				assert.True(t, strings.HasPrefix(err.Error(), c.wantReason+": "), err.Error())
			default:
				assert.Error(t, err)
			}
			assert.NoDirExists(t, filepath.Join(dir, stagingDir))
			assert.NoDirExists(t, filepath.Join(dir, replacedDir))
			assert.Equal(t, before, readDatabase(t, dir))
		})
	}
}
