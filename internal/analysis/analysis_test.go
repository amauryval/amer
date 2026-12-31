package analysis

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/store"
)

func Test_Analyzer_Analyze_DataFile(t *testing.T) {
	cases := []struct {
		name    string
		sources func(t *testing.T, r rig) map[string]Source
		query   string
		want    [][]any
	}{
		{
			name: "csv by its identifier",
			sources: func(t *testing.T, r rig) map[string]Source {
				return map[string]Source{"items": DataFile(setupFile(t, r, "data.csv", []byte("n,t\n1,a\n2,b\n")))}
			},
			query: "SELECT n, t FROM items ORDER BY n",
			want:  [][]any{{int64(1), "a"}, {int64(2), "b"}},
		},
		{
			name: "parquet by its identifier",
			sources: func(t *testing.T, r rig) map[string]Source {
				content := setupParquetBytes(t, "SELECT i AS n, 'x' || i AS t FROM range(1, 3) AS r(i)")
				return map[string]Source{"items": DataFile(setupFile(t, r, "data.parquet", content))}
			},
			query: "SELECT n, t FROM items ORDER BY n",
			want:  [][]any{{int64(1), "x1"}, {int64(2), "x2"}},
		},
		{
			name: "a join of a file and records",
			sources: func(t *testing.T, r rig) map[string]Source {
				return map[string]Source{
					"people": DataFile(setupFile(t, r, "people.csv", []byte("n,t\n1,a\n2,b\n"))),
					"items":  Records("SELECT 1 AS n UNION ALL SELECT 2"),
				}
			},
			query: "SELECT p.t, i.n FROM people AS p JOIN items AS i ON p.n = i.n ORDER BY i.n",
			want:  [][]any{{"a", int64(1)}, {"b", int64(2)}},
		},
		{
			name: "two files",
			sources: func(t *testing.T, r rig) map[string]Source {
				return map[string]Source{
					"a": DataFile(setupFile(t, r, "a.csv", []byte("n\n1\n2\n"))),
					"b": DataFile(setupFile(t, r, "b.csv", []byte("n\n1\n2\n3\n"))),
				}
			},
			query: "SELECT count(*) AS c FROM a, b",
			want:  [][]any{{int64(6)}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := setupRig(t)
			asked := Analysis{Sources: c.sources(t, r), Query: c.query}
			assert.Equal(t, c.want, setupAnswer(t, r.analyzer, asked))
		})
	}
}

func Test_Analyzer_Analyze_FileErrors(t *testing.T) {
	cases := []struct {
		name    string
		id      func(t *testing.T, r rig) string
		wantErr error
	}{
		{
			name:    "unknown identifier",
			id:      func(*testing.T, rig) string { return "missing" },
			wantErr: store.ErrNotFound,
		},
		{
			name: "file that cannot be read",
			id: func(t *testing.T, r rig) string {
				return setupFile(t, r, "data.parquet", setupParquetBytes(t, "SELECT 1 AS n")[:100])
			},
			wantErr: ErrUnreadable,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := setupRig(t)
			asked := Analysis{Sources: map[string]Source{"items": DataFile(c.id(t, r))}, Query: "SELECT * FROM items"}
			assert.ErrorIs(t, r.analyzer.Analyze(t.Context(), asked, setupDiscard), c.wantErr)
		})
	}
}

func Test_Analyzer_Analyze_QuestionErrors(t *testing.T) {
	cases := []struct {
		name  string
		asked Analysis
	}{
		{name: "bad syntax for DuckDB", asked: Analysis{Query: "SELEC 1"}},
		{name: "bad question to SQLite", asked: Analysis{Sources: map[string]Source{"items": Records("SELEC 1")}, Query: "SELECT n FROM items"}},
		{name: "source naming neither records nor file", asked: Analysis{Sources: map[string]Source{"items": {}}, Query: "SELECT 1 FROM items"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := setupRig(t)
			assert.ErrorIs(t, r.analyzer.Analyze(t.Context(), c.asked, setupDiscard), ErrQuestion)
		})
	}
}

func Test_Analyzer_Analyze_Scratch(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name      string
		read      func(cancel context.CancelFunc) func(*sql.Rows) error
		wantErr   error
		wantPanic bool
	}{
		{
			name: "after a success",
			read: func(context.CancelFunc) func(*sql.Rows) error { return setupDiscard },
		},
		{
			name:    "after an error",
			read:    func(context.CancelFunc) func(*sql.Rows) error { return func(*sql.Rows) error { return boom } },
			wantErr: boom,
		},
		{
			name: "after a cancel",
			read: func(cancel context.CancelFunc) func(*sql.Rows) error {
				return func(*sql.Rows) error {
					cancel()
					return nil
				}
			},
		},
		{
			name:      "after a panic",
			read:      func(context.CancelFunc) func(*sql.Rows) error { return func(*sql.Rows) error { panic("boom") } },
			wantPanic: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := setupRig(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			call := func() error { return r.analyzer.Analyze(ctx, setupOneRow(), c.read(cancel)) }
			if c.wantPanic {
				assert.Panics(t, func() { _ = call() })
			} else {
				assert.ErrorIs(t, call(), c.wantErr)
			}
			assert.Empty(t, setupScratch(t, r))
			assert.Equal(t, [][]any{{int64(1)}}, setupAnswer(t, r.analyzer, setupOneRow()))
		})
	}
}

func Test_Analyzer_Analyze_Shared(t *testing.T) {
	r := setupRig(t)
	question := func(v int64) Analysis {
		return Analysis{Sources: map[string]Source{"items": Records("SELECT ? AS n", v)}, Query: "SELECT n FROM items"}
	}
	first := setupAsync(func() answered { return setupAnswered(t.Context(), r.analyzer, question(1)) })
	second := setupAsync(func() answered { return setupAnswered(t.Context(), r.analyzer, question(2)) })
	got := setupReceive(t, first)
	require.NoError(t, got.err)
	assert.Equal(t, [][]any{{int64(1)}}, got.rows)
	got = setupReceive(t, second)
	require.NoError(t, got.err)
	assert.Equal(t, [][]any{{int64(2)}}, got.rows)
}

func Test_Analyzer_Analyze_Waiting(t *testing.T) {
	r := setupRig(t)
	release, held := setupHeld(t, r.analyzer)
	third := setupAsync(func() answered { return setupAnswered(t.Context(), r.analyzer, setupOneRow()) })
	select {
	case <-third:
		require.FailNow(t, "a question answered while both slots were held")
	default:
	}
	close(release)
	for _, done := range held {
		assert.NoError(t, setupReceive(t, done))
	}
	got := setupReceive(t, third)
	require.NoError(t, got.err)
	assert.Equal(t, [][]any{{int64(1)}}, got.rows)
}

func Test_Analyzer_Analyze_Visitors(t *testing.T) {
	r := setupRig(t)
	release, held := setupHeld(t, r.analyzer)

	other := rules.WithVisitor(t.Context(), "b")
	got := setupReceive(t, setupAsync(func() answered { return setupAnswered(other, r.analyzer, setupOneRow()) }))

	require.NoError(t, got.err)
	assert.Equal(t, [][]any{{int64(1)}}, got.rows)
	close(release)
	for _, done := range held {
		assert.NoError(t, setupReceive(t, done))
	}
}

func Test_Analyzer_Analyze_Canceled(t *testing.T) {
	r := setupRig(t)
	release, held := setupHeld(t, r.analyzer)
	ctx, cancel := context.WithCancel(t.Context())
	third := setupAsync(func() error { return r.analyzer.Analyze(ctx, setupOneRow(), setupDiscard) })
	cancel()
	assert.ErrorIs(t, setupReceive(t, third), context.Canceled)
	close(release)
	for _, done := range held {
		assert.NoError(t, setupReceive(t, done))
	}
}

func Test_Analyzer_Close(t *testing.T) {
	r := setupRig(t)
	entered := make(chan struct{}, 1)
	analyzer, err := New(r.dir, blockingStorage{Storage: r.storage, entered: entered}, r.reader, setupLogger())
	require.NoError(t, err)
	t.Cleanup(func() { _ = analyzer.Close() })
	answer := setupAsync(func() error { return analyzer.Analyze(t.Context(), setupOneRow(), setupDiscard) })
	setupReceive(t, entered)
	closed := setupAsync(analyzer.Close)
	assert.ErrorIs(t, setupReceive(t, answer), store.ErrClosed)
	assert.NoError(t, setupReceive(t, closed))
}

func Test_Analyzer_Analyze_Closed(t *testing.T) {
	cases := []struct {
		name  string
		asked Analysis
	}{
		{name: "a question of records", asked: setupOneRow()},
		{name: "a question without source", asked: Analysis{Query: "SELECT 1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := setupRig(t)
			require.NoError(t, r.analyzer.Close())
			assert.ErrorIs(t, r.analyzer.Analyze(t.Context(), c.asked, setupDiscard), store.ErrClosed)
		})
	}
}

func Test_New_Leftovers(t *testing.T) {
	r := setupRig(t)
	require.NoError(t, os.MkdirAll(filepath.Join(r.dir, "analysis", "former", "spill"), 0o700))
	analyzer, err := New(r.dir, r.storage, r.reader, setupLogger())
	require.NoError(t, err)
	t.Cleanup(func() { _ = analyzer.Close() })
	assert.NoDirExists(t, filepath.Join(r.dir, "analysis"))
}
