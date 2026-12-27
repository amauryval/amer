package store

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func setupTable(name string, columns ...string) string {
	defs := []string{
		"_rowid INTEGER PRIMARY KEY",
		"id TEXT NOT NULL UNIQUE",
		"created_at TEXT NOT NULL",
		"updated_at TEXT NOT NULL",
		"_version INTEGER NOT NULL",
	}
	return "CREATE TABLE " + name + " (" + strings.Join(append(defs, columns...), ", ") + ")"
}

func setupSeries(scripts ...string) Series {
	files := fstest.MapFS{}
	for i, script := range scripts {
		files[fmt.Sprintf("%04d_step.sql", i+1)] = &fstest.MapFile{Data: []byte(script)}
	}
	return Series{Files: files}
}

func setupItemsSeries() Series {
	return setupSeries(
		setupTable("parents", "title TEXT"),
		setupTable("items", "title TEXT NOT NULL", "body TEXT", "code TEXT UNIQUE", "payload", "parent_id TEXT REFERENCES parents(id)"),
		setupTable("links", "parent_id TEXT REFERENCES parents(id) DEFERRABLE INITIALLY DEFERRED"),
	)
}

func setupOptions(dir string, series ...Series) Options {
	return Options{Dir: dir, Series: series, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func setupStore(tb testing.TB, opts Options) *Store {
	tb.Helper()
	s, err := Open(context.Background(), opts)
	require.NoError(tb, err)
	tb.Cleanup(func() { _ = s.Close() })
	return s
}

func setupMigrated(tb testing.TB, dir string, series ...Series) {
	tb.Helper()
	require.NoError(tb, setupStore(tb, setupOptions(dir, series...)).Close())
}

func setupWrite(tb testing.TB, s *Store, fn func(*Tx) error) {
	tb.Helper()
	require.NoError(tb, s.Write(context.Background(), fn))
}

func setupCreate(tb testing.TB, s *Store, table string, values Record) Record {
	tb.Helper()
	var stored Record
	setupWrite(tb, s, func(tx *Tx) error {
		var err error
		stored, err = tx.Create(table, values)
		return err
	})
	return stored
}

func setupGet(tb testing.TB, s *Store, table, id string) Record {
	tb.Helper()
	var got Record
	setupWrite(tb, s, func(tx *Tx) error {
		var err error
		got, err = tx.Get(table, id)
		return err
	})
	return got
}

func setupCount(tb testing.TB, s *Store, query string) int {
	tb.Helper()
	rows, err := s.Query(context.Background(), query)
	require.NoError(tb, err)
	defer func() { _ = rows.Close() }()
	require.True(tb, rows.Next())
	var count int
	require.NoError(tb, rows.Scan(&count))
	return count
}

func setupIDs(tb testing.TB, s *Store, query string) map[string]bool {
	tb.Helper()
	rows, err := s.Query(context.Background(), query)
	require.NoError(tb, err)
	defer func() { _ = rows.Close() }()
	ids := map[string]bool{}
	for rows.Next() {
		var id string
		require.NoError(tb, rows.Scan(&id))
		ids[id] = true
	}
	require.NoError(tb, rows.Err())
	return ids
}
