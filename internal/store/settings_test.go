package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ReadSettings(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	kept, err := s.ReadSettings(t.Context())
	require.NoError(t, err)
	assert.Empty(t, kept)
}

func Test_WriteSettings(t *testing.T) {
	cases := []struct {
		name    string
		before  map[string]string
		changed map[string]string
		removed []string
		want    map[string]string
	}{
		{name: "two written and read back", changed: map[string]string{"a": "1", "b": "2"}, want: map[string]string{"a": "1", "b": "2"}},
		{name: "one overwritten and one removed in one call", before: map[string]string{"a": "1", "b": "2"}, changed: map[string]string{"a": "3"}, removed: []string{"b"}, want: map[string]string{"a": "3"}},
		{name: "a removal of an absent one", removed: []string{"missing"}, want: map[string]string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
			require.NoError(t, s.WriteSettings(t.Context(), c.before, nil))
			require.NoError(t, s.WriteSettings(t.Context(), c.changed, c.removed))
			kept, err := s.ReadSettings(t.Context())
			require.NoError(t, err)
			assert.Equal(t, c.want, kept)
		})
	}
}

func Test_Settings_Reopen(t *testing.T) {
	dir := t.TempDir()
	s, err := openScripts(setupOptions(dir, setupItemsSeries()))
	require.NoError(t, err)
	require.NoError(t, s.WriteSettings(t.Context(), map[string]string{"a": "1"}, nil))
	require.NoError(t, s.Close())

	reopened := setupStore(t, setupOptions(dir, setupItemsSeries()))
	kept, err := reopened.ReadSettings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"a": "1"}, kept)
}

func Test_Settings_BeforeTable(t *testing.T) {
	dir := t.TempDir()
	setupMigrated(t, dir, setupItemsSeries())
	db, err := sql.Open("sqlite", filepath.Join(dir, DatabaseFile))
	require.NoError(t, err)
	_, err = db.Exec("DROP TABLE _settings")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	s := setupStore(t, setupOptions(dir, setupItemsSeries()))
	kept, err := s.ReadSettings(t.Context())
	require.NoError(t, err)
	assert.Empty(t, kept)
	require.NoError(t, s.WriteSettings(t.Context(), map[string]string{"a": "1"}, nil))
}
