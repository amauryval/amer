package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Store_ListVersions(t *testing.T) {
	cases := []struct {
		name         string
		steps        func(tb testing.TB, s *Store)
		wantCurrent  string
		wantVersions []string
	}{
		{name: "a fresh instance", wantCurrent: "v1", wantVersions: []string{}},
		{name: "after a freeze", wantCurrent: "v2", wantVersions: []string{"v1"}, steps: func(tb testing.TB, s *Store) {
			setupServedBase(tb, s)
			setupCreateVersion(tb, s)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			if c.steps != nil {
				c.steps(t, s)
			}

			list := setupVersionList(t, s)

			assert.Equal(t, c.wantCurrent, list.Current)
			assert.Nil(t, list.CurrentUsedAt)
			assert.NotNil(t, list.Versions)
			assert.Equal(t, c.wantVersions, setupVersionNames(list))
		})
	}
}

func Test_Store_UsedVersion_Frozen(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	setupServedBase(t, s)
	s.UsedVersion("v1")
	used := setupVersionList(t, s).CurrentUsedAt
	require.NotNil(t, used)
	setupCreateVersion(t, s)

	list := setupVersionList(t, s)
	assert.Equal(t, "v2", list.Current)
	assert.Nil(t, list.CurrentUsedAt)
	require.Len(t, list.Versions, 1)
	assert.Equal(t, used, list.Versions[0].LastUsedAt)

	require.NoError(t, s.Close())
	s = setupStore(t, opts)

	reopened := setupVersionList(t, s).Versions[0].LastUsedAt
	require.NotNil(t, reopened)
	assert.True(t, used.Equal(*reopened))
}

func Test_Store_Current_Unserved(t *testing.T) {
	cases := []struct {
		name   string
		change func(tb testing.TB, version int) SchemaChange
	}{
		{name: "a served table renamed", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "things", `{"was":"items",`+itemsDefinition[1:])
		}},
		{name: "a served field dropped", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"parent","type":"relation","table":"parents"}]}`)
		}},
		{name: "a served field retyped", change: func(tb testing.TB, version int) SchemaChange {
			return setupPutJSON(tb, version, "items", `{"api":true,"fields":[{"name":"title","type":"integer"},`+
				`{"name":"parent","type":"relation","table":"parents"}]}`)
		}},
		{name: "a served table dropped", change: func(tb testing.TB, version int) SchemaChange {
			return setupDrop(version, "items")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)

			_, err := s.Change(context.Background(), c.change(t, setupVersion(t, s)))

			require.NoError(t, err)
		})
	}
}
