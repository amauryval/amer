package store

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupAPIStep(tb testing.TB, s *Store, change schema.VersionChange) string {
	tb.Helper()
	before := setupMigrationRecords(tb, s)
	_, err := s.Change(context.Background(), setupAPIChange(setupVersion(tb, s), change))
	require.NoError(tb, err)
	added := setupAddedNames(setupMigrationRecords(tb, s), before)
	require.Len(tb, added, 1)
	return added[0]
}

func setupTitle(name string) string {
	_, title, _ := strings.Cut(name, "_")
	return title
}

func Test_Open_FormerAPIs(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	setupServedBase(t, s)
	setupCreateVersion(t, s)
	setupExec(t, s,
		"CREATE TABLE _former_versions (number INTEGER PRIMARY KEY, content TEXT NOT NULL)",
		`INSERT INTO _former_versions (number, content) SELECT number, '{"on":true,"tables":[{"name":"items",`+
			`"table":"items","fields":[{"name":"title","field":"title"}]}]}' FROM _api_versions WHERE api = 'main'`,
		"DROP TABLE _api_versions",
		"ALTER TABLE _former_versions RENAME TO _api_versions",
		"CREATE TABLE _former_uses (number INTEGER PRIMARY KEY, used_at TEXT NOT NULL)",
		"INSERT INTO _former_uses (number, used_at) VALUES (1, '2026-01-02T03:04:00Z')",
		"DROP TABLE _api_uses",
		"ALTER TABLE _former_uses RENAME TO _api_uses",
	)
	require.NoError(t, s.Close())

	s = setupStore(t, opts)

	main := setupAPIRecord(t, s, "")
	assert.Equal(t, "v2", main.Current)
	require.Len(t, main.Versions, 1)
	assert.Equal(t, "v1", main.Versions[0].Name)
	assert.Equal(t, []schema.VersionTable{setupVersionTable("items", "items", "title")}, main.Versions[0].Tables)
	require.NotNil(t, main.Versions[0].LastUsedAt)
	assert.True(t, time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC).Equal(*main.Versions[0].LastUsedAt))
	assert.Equal(t, "v2", setupCreateVersion(t, s))
	require.NoError(t, s.Close())

	s = setupStore(t, opts)

	assert.Equal(t, []string{"v1", "v2"}, setupVersionNames(setupAPIRecord(t, s, "")))
	assert.Equal(t, "v3", setupAPIRecord(t, s, "").Current)
}

func Test_Store_APIMigrations(t *testing.T) {
	dir := t.TempDir()
	s := setupStore(t, setupWritten(t, dir))
	setupServedBase(t, s)
	created := setupAPIStep(t, s, schema.VersionChange{API: "shop", Create: true,
		Put: setupContentPtr(setupVersionTable("items", "items", "title"))})
	assert.Equal(t, "api_shop_create.sql", setupTitle(created))
	changed := setupAPIStep(t, s, schema.VersionChange{API: "shop",
		Put: setupContentPtr(schema.VersionTable{Name: "items", Table: "items", Allows: []string{schema.OpRead},
			Fields: []schema.VersionField{{Name: "title", Field: "title"}}})})
	assert.Equal(t, "api_shop_change.sql", setupTitle(changed))
	frozen := setupAPIStep(t, s, schema.VersionChange{API: "shop"})
	assert.Equal(t, "shop_v1_create.sql", setupTitle(frozen))
	setupAPIStep(t, s, schema.VersionChange{API: "shop"})
	retired := setupAPIStep(t, s, schema.VersionChange{API: "shop", Retire: &schema.Retirement{Keep: "v2"}})
	assert.Equal(t, "shop_versions_deprecate.sql", setupTitle(retired))
	text, err := s.MigrationText(context.Background(), retired)
	require.NoError(t, err)
	assert.Contains(t, text, "shop/v1")
	list := setupAPIList(t, s)
	require.NoError(t, s.Close())

	fresh := setupStore(t, setupWritten(t, dir))
	assert.Equal(t, list, setupAPIList(t, fresh))

	dropped := setupAPIStep(t, fresh, schema.VersionChange{API: "shop", Drop: true})
	assert.Equal(t, "api_shop_drop.sql", setupTitle(dropped))
}

func setupContentPtr(tables ...schema.VersionTable) *schema.VersionContent {
	content := setupContent(tables...)
	return &content
}

func setupExec(tb testing.TB, s *Store, statements ...string) {
	tb.Helper()
	ctx := context.Background()
	_, err := s.writer.ExecContext(ctx, "BEGIN IMMEDIATE")
	require.NoError(tb, err)
	for _, statement := range statements {
		_, err := s.writer.ExecContext(ctx, statement)
		require.NoError(tb, err)
	}
	require.NoError(tb, s.guard.commit(ctx, s.writer))
}
