package store

import (
	"context"
	"testing"
	"time"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const itemsDefinition = `{"api":true,"fields":[{"name":"title","type":"text"},{"name":"parent","type":"relation","table":"parents"}]}`

func setupServedBase(tb testing.TB, s *Store) {
	tb.Helper()
	setupChangeJSON(tb, s, "parents", `{"api":true,"fields":[{"name":"title","type":"text"}]}`)
	setupChangeJSON(tb, s, "items", itemsDefinition)
	setupChangeJSON(tb, s, "notes", `{"fields":[{"name":"title","type":"text"}]}`)
}

func setupBaseTables() []schema.VersionTable {
	return []schema.VersionTable{
		setupVersionTable("items", "items", "title", "parent"),
		setupVersionTable("parents", "parents", "title"),
	}
}

func setupVersionTable(name, table string, fields ...string) schema.VersionTable {
	served := schema.VersionTable{Allows: schema.Operations(), Name: name, Table: table, Fields: []schema.VersionField{}}
	for _, field := range fields {
		served.Fields = append(served.Fields, schema.VersionField{Name: field, Field: field})
	}
	return served
}

func setupContent(tables ...schema.VersionTable) schema.VersionContent {
	return schema.VersionContent{On: true, Tables: tables}
}

func setupVersionChange(version int, name string, put *schema.VersionContent, drop bool) SchemaChange {
	return SchemaChange{
		Change:  schema.Change{API: &schema.VersionChange{Name: name, Put: put, Drop: drop}},
		Version: version,
	}
}

func setupCreateVersion(tb testing.TB, s *Store) string {
	tb.Helper()
	name, _, err := s.CreateVersion(context.Background(), setupVersionChange(setupVersion(tb, s), "", nil, false))
	require.NoError(tb, err)
	return name
}

func setupPutVersion(tb testing.TB, s *Store, name string, content schema.VersionContent) int {
	tb.Helper()
	return setupChanged(tb, s, setupVersionChange(setupVersion(tb, s), name, &content, false))
}

func setupDropVersion(tb testing.TB, s *Store, name string) int {
	tb.Helper()
	return setupChanged(tb, s, setupVersionChange(setupVersion(tb, s), name, nil, true))
}

func setupVersionList(tb testing.TB, s *Store) APIRecord {
	tb.Helper()
	list, err := s.ListAPIs(context.Background())
	require.NoError(tb, err)
	return list.APIs[0]
}

func setupVersionNames(list APIRecord) []string {
	names := []string{}
	for _, version := range list.Versions {
		names = append(names, version.Name)
	}
	return names
}

func setupInvalidKeys(tb testing.TB, err error) []string {
	tb.Helper()
	var invalid *InvalidError
	require.ErrorAs(tb, err, &invalid)
	var keys []string
	for _, p := range invalid.Problems {
		keys = append(keys, p.Path+" "+p.Code)
	}
	return keys
}

func Test_Store_CreateVersion(t *testing.T) {
	cases := []struct {
		name       string
		steps      func(tb testing.TB, s *Store)
		wantName   string
		wantTables []schema.VersionTable
	}{
		{name: "the tables served", wantName: "v1", wantTables: setupBaseTables()},
		{name: "the tables as they are now", wantName: "v2", steps: func(tb testing.TB, s *Store) {
			setupCreateVersion(tb, s)
			setupChangeJSON(tb, s, "items", `{"api":true,"fields":[{"name":"title","type":"text"},`+
				`{"name":"parent","type":"relation","table":"parents"},{"name":"extra","type":"text"}]}`)
		}, wantTables: []schema.VersionTable{
			setupVersionTable("items", "items", "title", "parent", "extra"),
			setupVersionTable("parents", "parents", "title"),
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupServedBase(t, s)
			if c.steps != nil {
				c.steps(t, s)
			}

			name, _, err := s.CreateVersion(context.Background(), setupVersionChange(setupVersion(t, s), "", nil, false))

			require.NoError(t, err)
			assert.Equal(t, c.wantName, name)
			version, standing := setupSchema(s).Named("", name)
			require.Equal(t, schema.FrozenVersion, standing)
			assert.True(t, version.On)
			assert.Equal(t, c.wantTables, version.Tables)
		})
	}
}

func Test_Store_CreateVersion_Numbers(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	setupServedBase(t, s)
	assert.Equal(t, "v1", setupCreateVersion(t, s))
	assert.Equal(t, "v2", setupCreateVersion(t, s))
	setupDropVersion(t, s, "v1")
	require.NoError(t, s.Close())

	s = setupStore(t, opts)

	assert.Equal(t, "v3", setupCreateVersion(t, s))
	assert.Equal(t, []string{"v2", "v3"}, setupVersionNames(setupVersionList(t, s)))
}

func Test_Store_UsedVersion(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	setupServedBase(t, s)
	setupCreateVersion(t, s)
	wantVersion := setupVersion(t, s)
	wantMigrations := setupMigrationRecords(t, s)
	assert.Nil(t, setupVersionList(t, s).Versions[0].LastUsedAt)

	before := time.Now().UTC().Truncate(time.Minute)
	s.UsedVersion("", "v1")
	used := setupVersionList(t, s).Versions[0].LastUsedAt
	require.NotNil(t, used)
	assert.False(t, used.Before(before))
	assert.True(t, used.Equal(used.Truncate(time.Minute)))
	assert.Equal(t, wantVersion, setupVersion(t, s))
	assert.Equal(t, wantMigrations, setupMigrationRecords(t, s))

	require.NoError(t, s.Close())
	s = setupStore(t, opts)

	reopened := setupVersionList(t, s).Versions[0].LastUsedAt
	require.NotNil(t, reopened)
	assert.True(t, used.Equal(*reopened))
	assert.Equal(t, wantVersion, setupVersion(t, s))
	assert.Equal(t, wantMigrations, setupMigrationRecords(t, s))
}
