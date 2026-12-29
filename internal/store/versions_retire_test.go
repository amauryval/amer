package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupRetireChange(version int, keep string, deleted bool) SchemaChange {
	return SchemaChange{
		Change:  schema.Change{API: &schema.VersionChange{Retire: &schema.Retirement{Keep: keep, Delete: deleted}}},
		Version: version,
	}
}

func setupRetired(tb testing.TB, s *Store, keep string, deleted bool) []string {
	tb.Helper()
	retired, _, err := s.RetireVersions(context.Background(), setupRetireChange(setupVersion(tb, s), keep, deleted))
	require.NoError(tb, err)
	return retired
}

func Test_Store_RetireVersions(t *testing.T) {
	cases := []struct {
		name        string
		steps       func(tb testing.TB, s *Store)
		keep        string
		deleted     bool
		wantRetired []string
		wantNames   []string
		wantChanged bool
	}{
		{name: "the versions before the one kept deprecated", keep: "v2", wantRetired: []string{"v1"},
			wantNames: []string{"v1", "v2"}, wantChanged: true},
		{name: "deprecated again, nothing changes", keep: "v2", wantRetired: []string{"v1"},
			wantNames: []string{"v1", "v2"}, steps: func(tb testing.TB, s *Store) {
				setupRetired(tb, s, "v2", false)
			}},
		{name: "the versions before the one kept deleted", keep: "v2", deleted: true, wantRetired: []string{"v1"},
			wantNames: []string{"v2"}, wantChanged: true},
		{name: "nothing before the one kept", keep: "v1", wantRetired: []string{},
			wantNames: []string{"v1", "v2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			setupCreateVersion(t, s)
			setupCreateVersion(t, s)
			if c.steps != nil {
				c.steps(t, s)
			}
			before := setupVersion(t, s)

			retired, version, err := s.RetireVersions(context.Background(), setupRetireChange(before, c.keep, c.deleted))

			require.NoError(t, err)
			assert.Equal(t, c.wantRetired, retired)
			assert.Equal(t, c.wantNames, setupVersionNames(setupVersionList(t, s)))
			if c.wantChanged {
				assert.Equal(t, before+1, version)
			} else {
				assert.Equal(t, before, version)
			}
		})
	}
}
