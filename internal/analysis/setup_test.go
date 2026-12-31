package analysis

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const setupWait = 30 * time.Second

type rig struct {
	dir      string
	storage  *store.Store
	contents *files.Dir
	reader   *datafile.Reader
	analyzer *Analyzer
}

type answered struct {
	rows [][]any
	err  error
}

type blockingStorage struct {
	Storage
	entered chan<- struct{}
}

func (s blockingStorage) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	s.entered <- struct{}{}
	select {
	case <-ctx.Done():
	case <-time.After(setupWait):
	}
	return s.Storage.Query(ctx, query, args...)
}

func setupLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func setupRoom(int64) (func(), error) {
	return func() {}, nil
}

func setupRig(t *testing.T) rig {
	t.Helper()
	dir := t.TempDir()
	storage, err := store.Open(t.Context(), store.Options{Dir: t.TempDir(), Logger: setupLogger()})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, storage.Close()) })
	contents, err := files.Open(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, contents.Close()) })
	reader := datafile.New(dir, contents, setupRoom, setupLogger())
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
	analyzer, err := New(dir, storage, reader, setupLogger())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, analyzer.Close()) })
	return rig{dir: dir, storage: storage, contents: contents, reader: reader, analyzer: analyzer}
}

func setupFile(t *testing.T, r rig, name string, content []byte) string {
	t.Helper()
	data, err := r.contents.Keep(bytes.NewReader(content), name)
	require.NoError(t, err)
	record, err := r.storage.CreateFile(t.Context(), rules.Who{Administrator: true}, store.NewFile{Name: name, Source: data})
	require.NoError(t, err)
	return record[schema.ColumnID].(string)
}

func setupPath(t *testing.T, r rig, id string) string {
	t.Helper()
	found, err := r.storage.FindFile(t.Context(), id, rules.Who{Administrator: true})
	require.NoError(t, err)
	path, err := r.contents.Path(found.Content)
	require.NoError(t, err)
	return path
}

func setupParquetBytes(t *testing.T, query string) []byte {
	t.Helper()
	db, err := sql.Open("duckdb", "")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	path := filepath.Join(t.TempDir(), "data.parquet")
	_, err = db.Exec("COPY (" + query + ") TO " + duck.Literal(path) + " (FORMAT parquet)")
	require.NoError(t, err)
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return content
}

func setupOneRow() Analysis {
	return Analysis{Sources: map[string]Source{"items": Records("SELECT ? AS n", int64(1))}, Query: "SELECT n FROM items"}
}

func setupDiscard(*sql.Rows) error {
	return nil
}

func setupGate(entered chan<- struct{}, release <-chan struct{}) func(*sql.Rows) error {
	return func(*sql.Rows) error {
		entered <- struct{}{}
		select {
		case <-release:
			return nil
		case <-time.After(setupWait):
			return errors.New("the question was not released")
		}
	}
}

// setupHeld holds the places of who asks without a visitor.
func setupHeld(t *testing.T, a *Analyzer) (chan<- struct{}, []<-chan error) {
	t.Helper()
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	gate := setupGate(entered, release)
	var held []<-chan error
	for range 2 {
		held = append(held, setupAsync(func() error { return a.Analyze(t.Context(), setupOneRow(), gate) }))
	}
	setupReceive(t, entered)
	setupReceive(t, entered)
	return release, held
}

func setupScratch(t *testing.T, r rig) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(r.dir, "analysis"))
	require.NoError(t, err)
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func collect(rows *sql.Rows) ([][]any, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var got [][]any
	for rows.Next() {
		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		got = append(got, values)
	}
	return got, rows.Err()
}

func setupAnswered(ctx context.Context, a *Analyzer, asked Analysis) answered {
	var rows [][]any
	err := a.Analyze(ctx, asked, func(r *sql.Rows) (err error) {
		rows, err = collect(r)
		return err
	})
	return answered{rows: rows, err: err}
}

func setupAnswer(t *testing.T, a *Analyzer, asked Analysis) [][]any {
	t.Helper()
	got := setupAnswered(t.Context(), a, asked)
	require.NoError(t, got.err)
	return got.rows
}

func setupAsync[T any](fn func() T) <-chan T {
	done := make(chan T, 1)
	go func() { done <- fn() }()
	return done
}

func setupReceive[T any](t *testing.T, done <-chan T) T {
	t.Helper()
	select {
	case value := <-done:
		return value
	case <-time.After(setupWait):
		require.FailNow(t, "no answer within the bound")
		var zero T
		return zero
	}
}
