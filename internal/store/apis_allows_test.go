package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupAllowed(tb testing.TB, s *Store, allows map[string][]string) int {
	tb.Helper()
	version, err := s.Change(context.Background(), setupAPIChange(setupVersion(tb, s),
		schema.VersionChange{Allows: allows}))
	require.NoError(tb, err)
	return version
}

func setupMainTables(items, parents []string) []schema.VersionTable {
	return []schema.VersionTable{
		{Name: "items", Table: "items", Allows: items, Fields: []schema.VersionField{
			{Name: "title", Field: "title"}, {Name: "parent", Field: "parent"}}},
		{Name: "parents", Table: "parents", Allows: parents, Fields: []schema.VersionField{{Name: "title", Field: "title"}}},
	}
}

func Test_Store_MainAllows(t *testing.T) {
	read := []string{schema.OpRead}
	cases := []struct {
		name        string
		steps       func(tb testing.TB, s *Store)
		allows      map[string][]string
		wantChanged bool
		wantTables  []schema.VersionTable
	}{
		{name: "a table restricted, the order normalised", allows: map[string][]string{"items": {"update", "read"}},
			wantChanged: true, wantTables: setupMainTables([]string{schema.OpRead, schema.OpUpdate}, schema.Operations())},
		{name: "a table left out stays as it was", steps: func(tb testing.TB, s *Store) {
			setupAllowed(tb, s, map[string][]string{"parents": {schema.OpCreate}})
		}, allows: map[string][]string{"items": read, "parents": {schema.OpCreate}}, wantChanged: true,
			wantTables: setupMainTables(read, []string{schema.OpCreate})},
		{name: "all four said again after a restriction gives the four", steps: func(tb testing.TB, s *Store) {
			setupAllowed(tb, s, map[string][]string{"items": read})
		}, allows: map[string][]string{"items": schema.Operations()}, wantChanged: true,
			wantTables: setupMainTables(schema.Operations(), schema.Operations())},
		{name: "the same as in place changes nothing", allows: map[string][]string{"items": schema.Operations()},
			wantTables: setupMainTables(schema.Operations(), schema.Operations())},
		{name: "an empty map changes nothing", allows: map[string][]string{},
			wantTables: setupMainTables(schema.Operations(), schema.Operations())},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			s := setupStore(t, opts)
			setupServedBase(t, s)
			if c.steps != nil {
				c.steps(t, s)
			}
			before := setupVersion(t, s)

			version, err := s.Change(context.Background(), setupAPIChange(before, schema.VersionChange{Allows: c.allows}))

			require.NoError(t, err)
			assert.Equal(t, c.wantChanged, version != before)
			assert.Equal(t, c.wantTables, setupAPIRecord(t, s, "").Tables)
			require.NoError(t, s.Close())
			s = setupStore(t, opts)
			assert.Equal(t, c.wantTables, setupAPIRecord(t, s, "").Tables)
		})
	}
}

func Test_Store_MainAllowsFrozen(t *testing.T) {
	read := []string{schema.OpRead}
	s := setupStore(t, setupChangeOptions(t))
	setupServedBase(t, s)
	setupAllowed(t, s, map[string][]string{"items": read})
	setupFreezeAPI(t, s, "")
	setupAllowed(t, s, map[string][]string{"items": {schema.OpUpdate}})

	main := setupAPIRecord(t, s, "")
	require.Len(t, main.Versions, 1)
	assert.Equal(t, setupMainTables(read, schema.Operations()), main.Versions[0].Tables)
	assert.Equal(t, setupMainTables([]string{schema.OpUpdate}, schema.Operations()), main.Tables)
}

func Test_Store_MainAllowsProblems(t *testing.T) {
	cases := []struct {
		name         string
		allows       map[string][]string
		wantProblems []string
	}{
		{name: "a table unknown", allows: map[string][]string{"ghost": {schema.OpRead}},
			wantProblems: []string{"allows.ghost unknown"}},
		{name: "no operation", allows: map[string][]string{"items": {}},
			wantProblems: []string{"allows.items required"}},
		{name: "an unknown operation", allows: map[string][]string{"items": {"fly"}},
			wantProblems: []string{"allows.items values"}},
		{name: "an operation twice", allows: map[string][]string{"items": {schema.OpRead, schema.OpRead}},
			wantProblems: []string{"allows.items duplicate"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)

			_, err := s.Change(context.Background(), setupAPIChange(setupVersion(t, s),
				schema.VersionChange{Allows: c.allows}))

			assert.Equal(t, c.wantProblems, setupInvalidKeys(t, err))
		})
	}
}

func Test_Store_MainAllowsListener(t *testing.T) {
	spy := &listenerSpy{}
	s := setupChangeListened(t, spy)
	setupServedBase(t, s)
	spy.changed = nil

	setupAllowed(t, s, map[string][]string{"parents": {schema.OpRead}, "items": {schema.OpRead}})

	require.Len(t, spy.changed, 1)
	assert.Equal(t, []string{"items", "parents"}, spy.changed[0])
}

func Test_Store_MainAllowsMigration(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, setupWritten(t, dir))
	setupServedBase(t, s)

	name := setupAPIStep(t, s, schema.VersionChange{Allows: map[string][]string{"items": {schema.OpRead}}})

	assert.Equal(t, "api_main_change.sql", setupTitle(name))
	list := setupAPIList(t, s)
	require.NoError(t, s.Close())

	fresh := setupStore(t, setupWritten(t, dir))
	assert.Equal(t, list, setupAPIList(t, fresh))
}
