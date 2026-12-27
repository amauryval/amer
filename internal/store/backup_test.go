package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Migrate_Backups(t *testing.T) {
	dir := t.TempDir()
	first := setupComponent("a", setupTable("a_parents", "title TEXT"))
	second := setupComponent("a", setupTable("a_parents", "title TEXT"), setupTable("a_links"))

	setupMigrated(t, dir, first)
	assert.Empty(t, listBackups(t, dir))
	setupMigrated(t, dir, first)
	assert.Empty(t, listBackups(t, dir))

	s := setupStore(t, setupOptions(dir, first))
	setupCreate(t, s, "a_parents", Record{"title": "kept"})
	require.NoError(t, s.Close())

	setupMigrated(t, dir, second)
	backups := listBackups(t, dir)
	require.Len(t, backups, 1)
	assert.True(t, strings.HasPrefix(backups[0], "before-migration-1-"))

	backup, err := sql.Open("sqlite", filepath.Join(dir, backupDir, backups[0]))
	require.NoError(t, err)
	defer func() { _ = backup.Close() }()
	var parents, links int
	require.NoError(t, backup.QueryRow("SELECT count(*) FROM a_parents").Scan(&parents))
	assert.Equal(t, 1, parents)
	require.NoError(t, backup.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name = 'a_links'").Scan(&links))
	assert.Zero(t, links)
}

func Test_Migrate_BackupsKept(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, backupDir), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, backupDir, "keep.db"), nil, 0o600))

	var steps []string
	for i := 1; i <= 7; i++ {
		steps = append(steps, setupTable(fmt.Sprintf("a_t%d", i)))
		setupMigrated(t, dir, setupComponent("a", steps...))
	}

	backups := listBackups(t, dir)
	assert.Contains(t, backups, "keep.db")
	var versions []int
	for _, name := range backups {
		var version int
		if _, err := fmt.Sscanf(name, "before-migration-%d-", &version); err == nil {
			versions = append(versions, version)
		}
	}
	assert.Equal(t, []int{2, 3, 4, 5, 6}, versions)
}

func Test_Migrate_FailedBackupRemoved(t *testing.T) {
	dir := t.TempDir()
	first := setupComponent("a", setupTable("a_parents", "title TEXT"))
	second := setupComponent("a", setupTable("a_parents", "title TEXT"), setupTable("a_links"))
	broken := setupComponent("a", setupTable("a_parents", "title TEXT"), setupTable("a_links"), "CREATE TABLE broken (")

	setupMigrated(t, dir, first)
	setupMigrated(t, dir, second)
	before := listBackups(t, dir)
	require.Len(t, before, 1)

	for i := 0; i < 6; i++ {
		_, err := Open(context.Background(), setupOptions(dir, broken))
		assert.Error(t, err)
	}
	assert.Equal(t, before, listBackups(t, dir))
}

func listBackups(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, backupDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	require.NoError(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
