package archives

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type placement struct {
	name string
	at   where
}

func agos(reason Reason, days ...int) []string {
	var names []string
	for _, day := range days {
		names = append(names, agoName(day, reason))
	}
	return names
}

func withSuffix(names []string, suffix string) []string {
	var suffixed []string
	for _, name := range names {
		suffixed = append(suffixed, name+suffix)
	}
	return suffixed
}

func newestOf(tb testing.TB, dir string) string {
	tb.Helper()
	var newest time.Time
	var found string
	for _, name := range archivesOf(tb, dir) {
		parsed, ok := ParseName(name)
		if ok && parsed.MadeAt.After(newest) {
			newest, found = parsed.MadeAt, name
		}
	}
	require.NotEmpty(tb, found)
	return found
}

func except(names []string, drop string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return name == drop })
}

func keysOf(b *fakeBucket) []string {
	return slices.Collect(maps.Keys(b.objects))
}

func assertSent(tb testing.TB, dir string, b *fakeBucket, newest string) {
	tb.Helper()
	sent, ok := b.objects[newest+sealedSuffix]
	require.True(tb, ok, "the archive made is not sent")
	disk, err := os.ReadFile(filepath.Join(dir, directory, newest))
	require.NoError(tb, err)
	assert.Equal(tb, disk, openBytes(tb, testKey, sent))
	for name, label := range b.objects {
		if strings.HasSuffix(name, pinSuffix) {
			assert.Equal(tb, pinLabel, string(label), name)
		}
	}
}

func Test_Archives_Nightly(t *testing.T) {
	pinned := agoName(2, Asked)
	cases := []struct {
		name        string
		placed      []placement
		wantDisk    []string
		wantStorage []string
	}{
		{name: "the archive made is sent"},
		{
			name:        "an old archive missing there is sent",
			placed:      []placement{{name: agoName(2, Night), at: where{disk: true}}},
			wantDisk:    []string{agoName(2, Night)},
			wantStorage: []string{agoName(2, Night) + sealedSuffix},
		},
		{
			name:        "a pin of the disk is sent with its label",
			placed:      []placement{{name: pinned, at: where{disk: true, pinned: true}}},
			wantDisk:    []string{pinned, pinned + pinSuffix},
			wantStorage: []string{pinned + sealedSuffix, pinned + pinSuffix},
		},
		{
			name:        "what the retention prunes at once is neither kept nor sent",
			placed:      placeEach(where{disk: true}, agos(Asked, 1, 2, 3, 4, 5, 6)),
			wantDisk:    agos(Asked, 1, 2, 3, 4, 5),
			wantStorage: withSuffix(agos(Asked, 1, 2, 3, 4, 5), sealedSuffix),
		},
		{
			name:        "the storage is pruned by its own list",
			placed:      placeEach(where{storage: true}, agos(Asked, 1, 2, 3, 4, 5, 6)),
			wantStorage: withSuffix(agos(Asked, 1, 2, 3, 4, 5), sealedSuffix),
		},
		{
			name:        "a blank machine empties nothing",
			placed:      placeEach(where{storage: true}, agos(Night, 1, 2, 3)),
			wantStorage: withSuffix(agos(Night, 1, 2, 3), sealedSuffix),
		},
		{
			name: "a pin of the storage is kept by the storage prune",
			placed: append(placeEach(where{storage: true}, agos(Asked, 1, 2, 3, 4, 5)),
				placement{name: agoName(6, Asked), at: where{storage: true, pinned: true}}),
			wantStorage: append(withSuffix(agos(Asked, 1, 2, 3, 4, 5, 6), sealedSuffix), agoName(6, Asked)+pinSuffix),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, dir)
			contents := setupFiles(t, dir)
			b := setupBucket()
			a := setupArchives(t, dir, b)
			for _, p := range c.placed {
				placeArchive(t, dir, b, p.name, p.at)
			}

			require.NoError(t, a.Nightly(t.Context(), Night, setupSource(s, contents), nil))

			newest := newestOf(t, dir)
			assertSent(t, dir, b, newest)
			assert.ElementsMatch(t, c.wantDisk, except(archivesOf(t, dir), newest))
			assert.ElementsMatch(t, c.wantStorage, except(keysOf(b), newest+sealedSuffix))
		})
	}
}

func placeEach(at where, names []string) []placement {
	var placed []placement
	for _, name := range names {
		placed = append(placed, placement{name: name, at: at})
	}
	return placed
}

func Test_Archives_Nightly_failures(t *testing.T) {
	boom := errors.New("the storage is down")
	cases := []struct {
		name       string
		op         string
		placed     []placement
		wantPrefix string
	}{
		{name: "a failing listing", op: "list", wantPrefix: "copy to the storage:"},
		{name: "a failing send", op: "put", wantPrefix: "copy to the storage:"},
		{
			name:       "a failing prune of the storage",
			op:         "remove",
			placed:     placeEach(where{storage: true}, agos(Asked, 1, 2, 3, 4, 5, 6)),
			wantPrefix: "prune the storage:",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			s := setupStore(t, dir)
			contents := setupFiles(t, dir)
			b := setupBucket()
			a := setupArchives(t, dir, b)
			for _, p := range c.placed {
				placeArchive(t, dir, b, p.name, p.at)
			}
			b.fail[c.op] = boom

			err := a.Nightly(t.Context(), Night, setupSource(s, contents), nil)

			require.ErrorIs(t, err, boom)
			assert.True(t, strings.HasPrefix(err.Error(), c.wantPrefix), err.Error())
			assert.Contains(t, archivesOf(t, dir), newestOf(t, dir))
		})
	}
}

func Test_Archives_Nightly_sentNext(t *testing.T) {
	boom := errors.New("the storage is down")
	dir := t.TempDir()
	s := setupStore(t, dir)
	contents := setupFiles(t, dir)
	b := setupBucket()
	a := setupArchives(t, dir, b)
	older := agoName(1, Night)
	placeArchive(t, dir, b, older, where{disk: true})
	b.fail["put"] = boom

	err := a.Nightly(t.Context(), Night, setupSource(s, contents), nil)

	require.ErrorIs(t, err, boom)
	assert.Equal(t, []string{older}, except(archivesOf(t, dir), newestOf(t, dir)))
	assert.Empty(t, keysOf(b))
	delete(b.fail, "put")

	require.NoError(t, a.Nightly(t.Context(), Night, setupSource(s, contents), nil))

	newest := newestOf(t, dir)
	assertSent(t, dir, b, newest)
	assert.ElementsMatch(t, []string{older + sealedSuffix, newest + sealedSuffix}, keysOf(b))
}

func Test_Archives_Rotate_customRetention(t *testing.T) {
	dir := t.TempDir()
	storage := setupStore(t, dir)
	contents := setupFiles(t, dir)
	bucket := setupBucket()
	keeper := setupArchives(t, dir, bucket)

	pinned := agoName(8, Asked)
	surplus := agoName(7, Asked)
	placeArchive(t, dir, bucket, pinned, where{disk: true, storage: true})
	placeArchive(t, dir, bucket, surplus, where{disk: true, storage: true})
	require.NoError(t, keeper.Pin(t.Context(), pinned, "keep"))

	policy := Retention{Days: 7, Weeks: 4, Others: 1}
	require.NoError(t, keeper.Rotate(t.Context(), Asked, setupSource(storage, contents), nil, policy))
	newest := newestOf(t, dir)
	assert.ElementsMatch(t, []string{pinned, pinned + pinSuffix, newest}, archivesOf(t, dir))
	assert.ElementsMatch(t, []string{pinned + sealedSuffix, pinned + pinSuffix, newest + sealedSuffix}, keysOf(bucket))
}
