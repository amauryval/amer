package archives

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Archives_List(t *testing.T) {
	boom := errors.New("the storage is down")
	latest := agoName(1, Night)
	storedOnly := agoName(2, Asked)
	both := agoName(3, Night)
	cases := []struct {
		name         string
		noStorage    bool
		unreadable   bool
		wantNames    []string
		wantStorage  bool
		wantStorErr  bool
		wantOnDisk   []string
		wantOnStored []string
	}{
		{
			name:         "the disk and the storage merged, latest first",
			wantNames:    []string{latest, storedOnly, both},
			wantStorage:  true,
			wantOnDisk:   []string{latest, both},
			wantOnStored: []string{storedOnly, both},
		},
		{
			name:        "a storage that cannot be read leaves the disk listed",
			unreadable:  true,
			wantNames:   []string{latest, both},
			wantStorage: true,
			wantStorErr: true,
			wantOnDisk:  []string{latest, both},
		},
		{
			name:       "no storage",
			noStorage:  true,
			wantNames:  []string{latest, both},
			wantOnDisk: []string{latest, both},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			b := setupBucket()
			var bucket Bucket = b
			if c.noStorage {
				bucket = nil
			}
			a := setupArchives(t, dir, bucket)
			placeArchive(t, dir, b, latest, where{disk: true})
			placeArchive(t, dir, b, storedOnly, where{storage: true})
			placeArchive(t, dir, b, both, where{disk: true, storage: true})
			if c.unreadable {
				b.fail["list"] = boom
			}

			listing, err := a.List(t.Context())

			require.NoError(t, err)
			assert.Equal(t, c.wantStorage, listing.Storage)
			assert.Equal(t, c.wantStorErr, listing.StorageError)
			var names []string
			for _, info := range listing.Archives {
				names = append(names, info.Name)
				assert.Equal(t, slices.Contains(c.wantOnDisk, info.Name), info.OnDisk, info.Name)
				assert.Equal(t, slices.Contains(c.wantOnStored, info.Name) && !c.wantStorErr, info.OnStorage, info.Name)
			}
			assert.Equal(t, c.wantNames, names)
		})
	}
}

func Test_Archives_List_storageAsked(t *testing.T) {
	archive := agoName(2, Asked)
	a, b, _ := setupHeld(t, archive, where{storage: true})

	for range 3 {
		_, err := a.List(t.Context())
		require.NoError(t, err)
	}
	assert.Equal(t, 1, b.lists)

	a.remote.at = time.Now().Add(-2 * time.Minute)
	_, err := a.List(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 2, b.lists)

	require.NoError(t, a.Pin(t.Context(), archive, pinLabel))
	assert.Equal(t, 3, b.lists)
	_, err = a.List(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 4, b.lists)
	_, err = a.List(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 4, b.lists)
}
