package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupRenameAPI(tb testing.TB, s *Store, api, to string) {
	tb.Helper()
	_, err := s.Change(context.Background(), setupAPIChange(setupVersion(tb, s), schema.VersionChange{API: api, Rename: &to}))
	require.NoError(tb, err)
}

func Test_Store_RenameAPIKeeps(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	setupServedBase(t, s)
	setupCreateAPI(t, s, "shop")
	setupFreezeAPI(t, s, "shop")
	s.UsedVersion("shop", "v2")
	require.NoError(t, s.Close())
	s = setupStore(t, opts)
	s.UsedVersion("shop", "v1")
	before := setupAPIRecord(t, s, "shop")
	require.NotNil(t, before.CurrentUsedAt)
	require.NotNil(t, before.Versions[0].LastUsedAt)

	setupRenameAPI(t, s, "shop", "store")

	after := setupAPIRecord(t, s, "store")
	assert.Equal(t, before.Current, after.Current)
	assert.Equal(t, before.Tables, after.Tables)
	assert.Equal(t, before.Versions, after.Versions)
	assert.Equal(t, before.CurrentUsedAt, after.CurrentUsedAt)
	assert.NotContains(t, setupAPINames(t, s), "shop")
	require.NoError(t, s.Close())

	s = setupStore(t, opts)
	reopened := setupAPIRecord(t, s, "store")
	assert.Equal(t, before.Current, reopened.Current)
	assert.Equal(t, before.Tables, reopened.Tables)
	assert.Equal(t, setupVersionNames(before), setupVersionNames(reopened))
	require.NotNil(t, reopened.CurrentUsedAt)
	assert.True(t, before.CurrentUsedAt.Equal(*reopened.CurrentUsedAt))
	require.NotNil(t, reopened.Versions[0].LastUsedAt)
	assert.True(t, before.Versions[0].LastUsedAt.Equal(*reopened.Versions[0].LastUsedAt))
}

func Test_Store_RenameAPIRefused(t *testing.T) {
	cases := []struct {
		name         string
		api          string
		to           string
		taken        bool
		wantProblems []string
		wantSame     bool
		wantNotFound bool
	}{
		{name: "a name with a capital", api: "shop", to: "Store", wantProblems: []string{"name pattern"}},
		{name: "a reserved name", api: "shop", to: "api", wantProblems: []string{"name reserved"}},
		{name: "the name of another API", api: "shop", to: "blog", wantProblems: []string{"name duplicate"}},
		{name: "a name the project takes", api: "shop", to: "store", taken: true, wantProblems: []string{"name taken"}},
		{name: "its own name changes nothing", api: "shop", to: "shop", wantSame: true},
		{name: "the main API not renamed", api: "", to: "store", wantNotFound: true},
		{name: "an unknown API not renamed", api: "nope", to: "store", wantNotFound: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			setupCreateAPI(t, s, "shop")
			setupCreateAPI(t, s, "blog")
			before := setupVersion(t, s)
			names := setupAPINames(t, s)
			to := c.to

			version, err := s.Change(context.Background(), setupAPIChange(before,
				schema.VersionChange{API: c.api, Rename: &to, Taken: c.taken}))

			switch {
			case c.wantNotFound:
				assert.ErrorIs(t, err, ErrNotFound)
			case c.wantProblems != nil:
				assert.Equal(t, c.wantProblems, setupInvalidKeys(t, err))
			default:
				require.NoError(t, err)
				assert.Equal(t, before, version)
				assert.Equal(t, names, setupAPINames(t, s))
			}
		})
	}
}

func Test_Store_RenameAPINumbers(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupServedBase(t, s)
	setupCreateAPI(t, s, "front")
	setupFreezeAPI(t, s, "front")
	setupFreezeAPI(t, s, "front")
	setupFreezeAPI(t, s, "front")
	setupDeleteAPI(t, s, "front")
	setupCreateAPI(t, s, "shop")
	setupFreezeAPI(t, s, "shop")

	setupRenameAPI(t, s, "shop", "front")

	assert.Equal(t, "v2", setupAPIRecord(t, s, "front").Current)
	assert.Equal(t, "v2", setupFreezeAPI(t, s, "front"))
	assert.Equal(t, "v5", setupAPIRecord(t, s, "front").Current)
	assert.Equal(t, "v3", setupCreateAPI(t, s, "shop"))
}

func Test_Store_RenameAPIMigration(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, setupWritten(t, dir))
	setupServedBase(t, s)
	setupCreateAPI(t, s, "shop")
	to := "store"

	name := setupAPIStep(t, s, schema.VersionChange{API: "shop", Rename: &to})

	assert.Equal(t, "api_shop_rename_to_store.sql", setupTitle(name))
	text, err := s.MigrationText(context.Background(), name)
	require.NoError(t, err)
	assert.Contains(t, text, `"rename_api":{"from":"shop","to":"store"}`)
	list := setupAPIList(t, s)
	require.NoError(t, s.Close())

	fresh := setupStore(t, setupWritten(t, dir))
	assert.Equal(t, list, setupAPIList(t, fresh))
}
