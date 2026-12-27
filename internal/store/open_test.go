package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Open_Locking(t *testing.T) {
	dir := t.TempDir()
	first := setupStore(t, setupOptions(dir, setupItemsSeries()))
	start := time.Now()
	_, err := Open(context.Background(), setupOptions(dir, setupItemsSeries()))
	assert.ErrorIs(t, err, ErrLocked)
	assert.Less(t, time.Since(start), 2*time.Second)
	require.NoError(t, first.Close())
	setupStore(t, setupOptions(dir, setupItemsSeries()))
}

func Test_Open_Directories(t *testing.T) {
	names := []string{"with space", "question?mark", "hash#mark", "percent%mark"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), name)
			setupStore(t, setupOptions(dir, setupItemsSeries()))
			_, err := os.Stat(filepath.Join(dir, databaseFile))
			require.NoError(t, err)
		})
	}
}

func Test_Open_Settings(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	cases := []pragmaCase{
		{pragma: "journal_mode", want: "wal"},
		{pragma: "synchronous", want: "2"},
		{pragma: "foreign_keys", want: "1"},
		{pragma: "recursive_triggers", want: "1"},
		{pragma: "busy_timeout", want: "5000"},
	}
	assertPragmas(t, s, cases)
}

type pragmaCase struct {
	pragma string
	want   string
}

func assertPragmas(t *testing.T, s *Store, cases []pragmaCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.pragma, func(t *testing.T) {
			var got string
			require.NoError(t, s.writer.QueryRowContext(context.Background(), "PRAGMA "+c.pragma).Scan(&got))
			assert.Equal(t, c.want, got)
		})
	}
}

func Test_Open_SettingsRestored(t *testing.T) {
	series := setupSeries(setupTable("items", "title TEXT"), "PRAGMA recursive_triggers = OFF; PRAGMA ignore_check_constraints = ON;")
	s := setupStore(t, setupOptions(t.TempDir(), series))
	assertPragmas(t, s, []pragmaCase{
		{pragma: "foreign_keys", want: "1"},
		{pragma: "synchronous", want: "2"},
		{pragma: "recursive_triggers", want: "1"},
		{pragma: "ignore_check_constraints", want: "0"},
	})
}

func Test_olderVersion(t *testing.T) {
	cases := []struct {
		name    string
		version string
		want    bool
	}{
		{name: "a patch below the required one", version: "3.51.2", want: true},
		{name: "the required one", version: "3.51.3"},
		{name: "a later minor", version: "3.54.1"},
		{name: "a later major", version: "4.0.0"},
		{name: "a missing patch", version: "3.51", want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, olderVersion(c.version, "3.51.3"))
		})
	}
}

func Test_Open_ChangedByAnotherTool(t *testing.T) {
	dir := t.TempDir()
	setupMigrated(t, dir, setupItemsSeries())
	db, err := sql.Open("sqlite", filepath.Join(dir, databaseFile))
	require.NoError(t, err)
	_, err = db.Exec("ALTER TABLE items ADD COLUMN z TEXT")
	require.NoError(t, err)
	require.NoError(t, db.Close())
	_, err = Open(context.Background(), setupOptions(dir, setupItemsSeries()))
	assert.ErrorContains(t, err, "changed by another tool")
}

func Test_Open_Tables(t *testing.T) {
	valid := setupTable("items", "title TEXT")
	replace := func(old, replacement string) string {
		return strings.Replace(valid, old, replacement, 1)
	}
	cases := []struct {
		name   string
		script string
		want   string
	}{
		{name: "a missing _rowid", script: replace("_rowid INTEGER PRIMARY KEY, ", ""), want: "_rowid must be declared INTEGER PRIMARY KEY"},
		{name: "a missing id", script: replace("id TEXT NOT NULL UNIQUE, ", ""), want: "column id must be declared and NOT NULL"},
		{name: "a missing created_at", script: replace("created_at TEXT NOT NULL, ", ""), want: "column created_at must be declared and NOT NULL"},
		{name: "a missing updated_at", script: replace("updated_at TEXT NOT NULL, ", ""), want: "column updated_at must be declared and NOT NULL"},
		{name: "a missing _version", script: replace("_version INTEGER NOT NULL, ", ""), want: "column _version must be declared and NOT NULL"},
		{name: "an id not TEXT", script: replace("id TEXT", "id INTEGER"), want: "id must be declared TEXT"},
		{name: "an id not UNIQUE", script: replace(" UNIQUE", ""), want: "id must be UNIQUE"},
		{name: "a nullable id", script: replace("id TEXT NOT NULL", "id TEXT"), want: "column id must be declared and NOT NULL"},
		{name: "a nullable created_at", script: replace("created_at TEXT NOT NULL", "created_at TEXT"), want: "column created_at must be declared and NOT NULL"},
		{name: "a nullable updated_at", script: replace("updated_at TEXT NOT NULL", "updated_at TEXT"), want: "column updated_at must be declared and NOT NULL"},
		{name: "a nullable _version", script: replace("_version INTEGER NOT NULL", "_version INTEGER"), want: "column _version must be declared and NOT NULL"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Open(context.Background(), setupOptions(t.TempDir(), setupSeries(c.script)))
			assert.ErrorContains(t, err, c.want)
		})
	}
}
