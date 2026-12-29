package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupAPIChange(version int, change schema.VersionChange) SchemaChange {
	return SchemaChange{Change: schema.Change{API: &change}, Version: version}
}

func setupAPIList(tb testing.TB, s *Store) APIList {
	tb.Helper()
	list, err := s.ListAPIs(context.Background())
	require.NoError(tb, err)
	return list
}

func setupAPINames(tb testing.TB, s *Store) []string {
	tb.Helper()
	names := []string{}
	for _, record := range setupAPIList(tb, s).APIs {
		names = append(names, record.Name)
	}
	return names
}

func setupAPIRecord(tb testing.TB, s *Store, api string) APIRecord {
	tb.Helper()
	if api == "" {
		api = schema.MainAPI
	}
	for _, record := range setupAPIList(tb, s).APIs {
		if record.Name == api {
			return record
		}
	}
	require.FailNow(tb, "no API "+api)
	return APIRecord{}
}

func setupCreateAPI(tb testing.TB, s *Store, api string) string {
	tb.Helper()
	name, _, err := s.CreateVersion(context.Background(), setupAPIChange(setupVersion(tb, s),
		schema.VersionChange{API: api, Create: true, Put: &schema.VersionContent{Tables: setupBaseTables()}}))
	require.NoError(tb, err)
	return name
}

func setupFreezeAPI(tb testing.TB, s *Store, api string) string {
	tb.Helper()
	name, _, err := s.CreateVersion(context.Background(), setupAPIChange(setupVersion(tb, s),
		schema.VersionChange{API: api}))
	require.NoError(tb, err)
	return name
}

func setupDeleteAPI(tb testing.TB, s *Store, api string) {
	tb.Helper()
	_, err := s.Change(context.Background(), setupAPIChange(setupVersion(tb, s),
		schema.VersionChange{API: api, Drop: true}))
	require.NoError(tb, err)
}

func setupShopVersions(tb testing.TB, s *Store) {
	tb.Helper()
	setupCreateAPI(tb, s, "shop")
	setupFreezeAPI(tb, s, "shop")
	setupFreezeAPI(tb, s, "shop")
	setupFreezeAPI(tb, s, "")
}

func Test_Store_CreateAPI(t *testing.T) {
	cases := []struct {
		name         string
		api          string
		steps        func(tb testing.TB, s *Store)
		wantName     string
		wantProblems []string
	}{
		{name: "a named API made with its current version", api: "shop", wantName: "v1"},
		{name: "a name taken by a named API", api: "shop", steps: func(tb testing.TB, s *Store) {
			setupCreateAPI(tb, s, "shop")
		}, wantProblems: []string{"name duplicate"}},
		{name: "a name with a capital", api: "Shop", wantProblems: []string{"name pattern"}},
		{name: "a reserved name", api: "api", wantProblems: []string{"name reserved"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			if c.steps != nil {
				c.steps(t, s)
			}

			name, _, err := s.CreateVersion(context.Background(), setupAPIChange(setupVersion(t, s),
				schema.VersionChange{API: c.api, Create: true, Put: &schema.VersionContent{Tables: setupBaseTables()}}))

			if c.wantProblems != nil {
				assert.Equal(t, c.wantProblems, setupInvalidKeys(t, err))
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantName, name)
			record := setupAPIRecord(t, s, c.api)
			assert.Equal(t, "v1", record.Current)
			assert.Equal(t, setupBaseTables(), record.Tables)
			assert.NotNil(t, record.Versions)
			assert.Empty(t, record.Versions)
		})
	}
}

func Test_Store_ListAPIs(t *testing.T) {
	cases := []struct {
		name      string
		steps     func(tb testing.TB, s *Store)
		wantNames []string
	}{
		{name: "the main API alone", wantNames: []string{"main"}},
		{name: "the named APIs after main, by name", wantNames: []string{"main", "blog", "shop"}, steps: func(tb testing.TB, s *Store) {
			setupCreateAPI(tb, s, "shop")
			setupCreateAPI(tb, s, "blog")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			if c.steps != nil {
				c.steps(t, s)
			}

			list := setupAPIList(t, s)

			assert.Equal(t, c.wantNames, setupAPINames(t, s))
			assert.Equal(t, setupBaseTables(), list.APIs[0].Tables)
			for _, record := range list.APIs[1:] {
				assert.NotNil(t, record.Tables)
			}
		})
	}
}

func Test_Store_FreezeAPI(t *testing.T) {
	cases := []struct {
		name         string
		api          string
		steps        func(tb testing.TB, s *Store)
		wantName     string
		wantCurrent  string
		wantVersions []string
		wantTables   []schema.VersionTable
	}{
		{name: "the main API frozen", wantName: "v1", wantCurrent: "v2", wantVersions: []string{"v1"}, wantTables: setupBaseTables()},
		{name: "a named API frozen, its next number a copy of its current one", api: "shop",
			steps: func(tb testing.TB, s *Store) {
				setupCreateAPI(tb, s, "shop")
			}, wantName: "v1", wantCurrent: "v2", wantVersions: []string{"v1"}, wantTables: setupBaseTables()},
		{name: "a named API frozen twice", api: "shop",
			steps: func(tb testing.TB, s *Store) {
				setupCreateAPI(tb, s, "shop")
				setupFreezeAPI(tb, s, "shop")
			}, wantName: "v2", wantCurrent: "v3", wantVersions: []string{"v1", "v2"}, wantTables: setupBaseTables()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			if c.steps != nil {
				c.steps(t, s)
			}

			name := setupFreezeAPI(t, s, c.api)

			assert.Equal(t, c.wantName, name)
			record := setupAPIRecord(t, s, c.api)
			assert.Equal(t, c.wantCurrent, record.Current)
			assert.Equal(t, c.wantVersions, setupVersionNames(record))
			assert.Equal(t, c.wantTables, record.Tables)
		})
	}
}

func Test_Store_RetireAPI(t *testing.T) {
	cases := []struct {
		name        string
		deleted     bool
		wantRetired []string
		wantShop    []string
	}{
		{name: "the versions before the one kept deprecated", wantRetired: []string{"v1"}, wantShop: []string{"v1", "v2"}},
		{name: "the versions before the one kept deleted", deleted: true, wantRetired: []string{"v1"}, wantShop: []string{"v2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			setupShopVersions(t, s)

			retired, _, err := s.RetireVersions(context.Background(), setupAPIChange(setupVersion(t, s),
				schema.VersionChange{API: "shop", Retire: &schema.Retirement{Keep: "v2", Delete: c.deleted}}))

			require.NoError(t, err)
			assert.Equal(t, c.wantRetired, retired)
			shop := setupAPIRecord(t, s, "shop")
			assert.Equal(t, c.wantShop, setupVersionNames(shop))
			if !c.deleted {
				assert.NotNil(t, shop.Versions[0].DeprecatedAt)
				assert.Nil(t, shop.Versions[1].DeprecatedAt)
			}
			assert.Nil(t, setupAPIRecord(t, s, "").Versions[0].DeprecatedAt)
		})
	}
}

func Test_Store_DeleteAPI(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	setupServedBase(t, s)
	setupCreateAPI(t, s, "shop")
	setupFreezeAPI(t, s, "shop")

	setupDeleteAPI(t, s, "shop")
	assert.Equal(t, []string{"main"}, setupAPINames(t, s))
	assert.Equal(t, "v3", setupCreateAPI(t, s, "shop"))

	require.NoError(t, s.Close())
	s = setupStore(t, opts)

	setupDeleteAPI(t, s, "shop")
	assert.Equal(t, "v4", setupCreateAPI(t, s, "shop"))
}

func Test_Store_APIUses(t *testing.T) {
	cases := []struct {
		name     string
		api      string
		wantShop bool
		wantMain bool
	}{
		{name: "a use of a named API's version", api: "shop", wantShop: true},
		{name: "a use of the main API's version", api: "", wantMain: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			s := setupStore(t, opts)
			setupServedBase(t, s)
			setupCreateAPI(t, s, "shop")
			s.UsedVersion(c.api, "v1")
			assertUses := func(s *Store) {
				assert.Equal(t, c.wantShop, setupAPIRecord(t, s, "shop").CurrentUsedAt != nil)
				assert.Equal(t, c.wantMain, setupAPIRecord(t, s, "").CurrentUsedAt != nil)
			}

			assertUses(s)
			require.NoError(t, s.Close())
			s = setupStore(t, opts)

			assertUses(s)
		})
	}
}
