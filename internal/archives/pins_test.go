package archives

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

const unknownArchive = "20261229T030000Z-night.zip"

func setupHeld(tb testing.TB, name string, held where) (*Archives, *fakeBucket, string) {
	tb.Helper()
	dir := tb.TempDir()
	b := setupBucket()
	a := setupArchives(tb, dir, b)
	placeArchive(tb, dir, b, name, held)
	return a, b, dir
}

func infoOf(tb testing.TB, a *Archives, name string) Info {
	tb.Helper()
	listing, err := a.List(tb.Context())
	require.NoError(tb, err)
	for _, info := range listing.Archives {
		if info.Name == name {
			return info
		}
	}
	require.Failf(tb, "not listed", "%s", name)
	return Info{}
}

func Test_Archives_Pin(t *testing.T) {
	archive := agoName(2, Asked)
	cases := []struct {
		name    string
		held    where
		target  string
		label   string
		wantErr error
	}{
		{name: "a disk archive", held: where{disk: true}, label: "keep"},
		{name: "a storage archive", held: where{storage: true}, label: "keep"},
		{name: "a pin relabelled", held: where{disk: true, pinned: true}, label: "other"},
		{name: "an unknown name", target: unknownArchive, label: "keep", wantErr: store.ErrNotFound},
		{name: "a name that is no archive", target: "notes.txt", label: "keep", wantErr: store.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b, _ := setupHeld(t, archive, c.held)
			target := archive
			if c.target != "" {
				target = c.target
			}

			err := a.Pin(t.Context(), target, c.label)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			info := infoOf(t, a, archive)
			assert.True(t, info.Pinned)
			assert.Equal(t, c.label, info.Label)
			if c.held.storage {
				assert.Equal(t, c.label, string(b.objects[archive+pinSuffix]))
			}
		})
	}
}

func Test_Archives_Unpin(t *testing.T) {
	archive := agoName(2, Asked)
	cases := []struct {
		name    string
		held    where
		target  string
		wantErr error
	}{
		{name: "a pinned disk archive", held: where{disk: true, pinned: true}},
		{name: "a pinned storage archive", held: where{storage: true, pinned: true}},
		{name: "an unknown name", target: unknownArchive, wantErr: store.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b, _ := setupHeld(t, archive, c.held)
			target := archive
			if c.target != "" {
				target = c.target
			}

			err := a.Unpin(t.Context(), target)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.False(t, infoOf(t, a, archive).Pinned)
			_, pinned := b.objects[archive+pinSuffix]
			assert.False(t, pinned)
		})
	}
}

func Test_Archives_Remove(t *testing.T) {
	archive := agoName(2, Asked)
	cases := []struct {
		name     string
		held     where
		target   string
		wantErr  error
		wantKept bool
	}{
		{name: "an unpinned disk archive", held: where{disk: true}},
		{name: "an unpinned storage archive", held: where{storage: true}},
		{name: "a pinned disk archive", held: where{disk: true, pinned: true}, wantErr: ErrPinned, wantKept: true},
		{name: "a pinned storage archive", held: where{storage: true, pinned: true}, wantErr: ErrPinned, wantKept: true},
		{name: "an unknown name", target: unknownArchive, wantErr: store.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b, dir := setupHeld(t, archive, c.held)
			target := archive
			if c.target != "" {
				target = c.target
			}

			err := a.Remove(t.Context(), target)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
			} else {
				require.NoError(t, err)
			}
			kept := slices.Contains(archivesOf(t, dir), archive) || slices.Contains(keysOf(b), archive+sealedSuffix)
			assert.Equal(t, c.wantKept, kept)
		})
	}
}

func Test_Archives_Discard(t *testing.T) {
	archive := agoName(2, Asked)
	cases := []struct {
		name   string
		held   where
		target string
	}{
		{name: "a disk archive", held: where{disk: true}},
		{name: "a name not on the disk", target: unknownArchive},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, _, dir := setupHeld(t, archive, c.held)
			target := archive
			if c.target != "" {
				target = c.target
			}

			require.NoError(t, a.Discard(target))

			assert.NotContains(t, archivesOf(t, dir), archive)
		})
	}
}

func Test_Archives_Exists(t *testing.T) {
	archive := agoName(2, Asked)
	cases := []struct {
		name    string
		held    where
		target  string
		wantErr error
	}{
		{name: "a disk archive", held: where{disk: true}},
		{name: "a storage archive", held: where{storage: true}},
		{name: "an unknown name", target: unknownArchive, wantErr: store.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, _, _ := setupHeld(t, archive, c.held)
			target := archive
			if c.target != "" {
				target = c.target
			}

			err := a.Exists(t.Context(), target)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
