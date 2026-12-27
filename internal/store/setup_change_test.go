package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/require"
)

const (
	fieldTitle  = `{"name":"title","type":"text"}`
	fieldNumber = `{"name":"n","type":"integer"}`
)

func setupChangeOptions(tb testing.TB) Options {
	tb.Helper()
	opts := setupOptions(tb.TempDir())
	opts.MigrationsDir = filepath.Join(tb.TempDir(), "migrations")
	return opts
}

func setupReplayOptions(tb testing.TB, opts Options) Options {
	tb.Helper()
	replay := setupOptions(tb.TempDir())
	replay.MigrationsDir = opts.MigrationsDir
	return replay
}

func setupCopyOptions(tb testing.TB, opts Options) Options {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join(opts.Dir, databaseFile))
	require.NoError(tb, err)
	copied := setupOptions(tb.TempDir())
	copied.MigrationsDir = opts.MigrationsDir
	require.NoError(tb, os.WriteFile(filepath.Join(copied.Dir, databaseFile), data, 0o600))
	return copied
}

func setupPut(tb testing.TB, version int, table string, fields ...string) SchemaChange {
	tb.Helper()
	return setupPutJSON(tb, version, table, `{"fields":[`+strings.Join(fields, ",")+`]}`)
}

func setupPutJSON(tb testing.TB, version int, table, definition string) SchemaChange {
	tb.Helper()
	decoded, err := schema.DecodeDefinition([]byte(definition))
	require.NoError(tb, err)
	return SchemaChange{Change: schema.Change{Table: table, Put: decoded}, Version: version}
}

func setupDrop(version int, table string) SchemaChange {
	return SchemaChange{Change: schema.Change{Table: table, Drop: true}, Version: version}
}

func setupVersion(tb testing.TB, s *Store) int {
	tb.Helper()
	described, err := s.Describe(context.Background())
	require.NoError(tb, err)
	return described.Version
}

func setupPlanned(tb testing.TB, s *Store, change SchemaChange) SchemaPlan {
	tb.Helper()
	planned, err := s.Plan(context.Background(), change)
	require.NoError(tb, err)
	return planned
}

func setupChanged(tb testing.TB, s *Store, change SchemaChange) int {
	tb.Helper()
	version, err := s.Change(context.Background(), change)
	require.NoError(tb, err)
	return version
}

func setupApply(tb testing.TB, s *Store, table string, fields ...string) int {
	tb.Helper()
	return setupChanged(tb, s, setupPut(tb, setupVersion(tb, s), table, fields...))
}

func setupFiles(tb testing.TB, dir string) []string {
	tb.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(tb, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func setupWriteFile(tb testing.TB, dir, name, content string) {
	tb.Helper()
	require.NoError(tb, os.MkdirAll(dir, 0o755))
	require.NoError(tb, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
}

func setupRowID(tb testing.TB, s *Store, table, id string) int64 {
	tb.Helper()
	rows, err := s.Query(context.Background(), "SELECT _rowid FROM "+table+" WHERE id = ?", id)
	require.NoError(tb, err)
	defer func() { _ = rows.Close() }()
	require.True(tb, rows.Next())
	var rowid int64
	require.NoError(tb, rows.Scan(&rowid))
	return rowid
}
