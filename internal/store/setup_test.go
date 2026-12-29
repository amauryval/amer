package store

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/amauryval/amer/internal/schema"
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

// setupSeries holds scripts applied one by one as changes of the administrator, the only way to put in
// place a table or a rule the admin could not write. With a Component, they are its files.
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
	s, err := openScripts(opts)
	require.NoError(tb, err)
	tb.Cleanup(func() { _ = s.Close() })
	return s
}

// openScripts opens a store, then applies the scripts of its series without a component that are not
// in place yet.
func openScripts(opts Options) (*Store, error) {
	var scripts []migration
	var components []Series
	files := 0
	for _, series := range opts.Series {
		read, err := readSeries(series)
		if err != nil {
			return nil, err
		}
		if series.Component == "" {
			scripts = read
			continue
		}
		components = append(components, series)
		files += len(read)
	}
	hooks := opts.Hooks
	opts.Series = components
	if len(scripts) > 0 {
		opts.Hooks = nil
	}
	s, err := Open(context.Background(), opts)
	if err != nil || len(scripts) == 0 {
		return s, err
	}
	for _, m := range scripts[min(s.catalog.Load().version-files, len(scripts)):] {
		if err := applyScript(s, m.script); err != nil {
			return nil, errors.Join(err, s.Close())
		}
	}
	if len(hooks) == 0 {
		return s, nil
	}
	if err := s.Close(); err != nil {
		return nil, err
	}
	opts.Hooks = hooks
	return Open(context.Background(), opts)
}

func applyScript(s *Store, script string) error {
	block, err := readBlock(script)
	if err != nil {
		return err
	}
	var failure error
	err = s.onWriter(context.Background(), func(ctx context.Context) {
		_, failure = s.applyChange(ctx, schema.Change{}, &schema.Effect{Statements: []string{script}, Block: block}, false)
	})
	return errors.Join(err, failure)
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
