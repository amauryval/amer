package store

import (
	"context"
	"errors"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	uniqueItemsAB = "CREATE UNIQUE INDEX items_ab ON items (a, b)"
)

func setupUniqueStore(tb testing.TB, scripts ...string) *Store {
	tb.Helper()
	return setupStore(tb, setupOptions(tb.TempDir(), setupSeries(scripts...)))
}

func setupCreateError(s *Store, table string, values Record) error {
	return s.Write(context.Background(), func(tx *Tx) error {
		_, err := tx.Create(table, values)
		return err
	})
}

func setupUpdateError(tb testing.TB, s *Store, table, id string, values Record) error {
	tb.Helper()
	record := setupGet(tb, s, table, id)
	return s.Write(context.Background(), func(tx *Tx) error {
		_, err := tx.Update(table, id, record[columnVersion].(int64), values)
		return err
	})
}

func requireUniqueProblems(tb testing.TB, err error, want ...schema.Problem) {
	tb.Helper()
	var invalid *InvalidError
	require.ErrorAs(tb, err, &invalid)
	assert.ElementsMatch(tb, want, invalid.Problems)
	assert.ErrorIs(tb, err, ErrConstraint)
}

func uniqueProblem(path string, fields ...string) schema.Problem {
	return schema.Problem{Path: path, Code: schema.CodeUnique, Params: map[string]any{"fields": fields}}
}

func Test_Store_Unique_Index(t *testing.T) {
	cases := []struct {
		name    string
		scripts []string
		first   Record
		second  Record
		path    string
		fields  []string
	}{
		{name: "a unique index of two fields", scripts: []string{
			setupTable("items", "a TEXT", "b TEXT"), uniqueItemsAB,
		}, first: Record{"a": "x", "b": "y"}, second: Record{"a": "x", "b": "y"}, path: "a", fields: []string{"a", "b"}},
		{name: "a table-level unique of two fields", scripts: []string{
			setupTable("items", "a TEXT", "b TEXT", "UNIQUE (a, b)"),
		}, first: Record{"a": "x", "b": "y"}, second: Record{"a": "x", "b": "y"}, path: "a", fields: []string{"a", "b"}},
		{name: "a column left out at create counts with its default", scripts: []string{
			setupTable("items", "a TEXT", "b TEXT DEFAULT 'd'"), uniqueItemsAB,
		}, first: Record{"a": "x"}, second: Record{"a": "x"}, path: "a", fields: []string{"a", "b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupUniqueStore(t, c.scripts...)
			setupCreatedID(t, s, "items", c.first)

			err := setupCreateError(s, "items", c.second)

			requireUniqueProblems(t, err, uniqueProblem(c.path, c.fields...))
		})
	}
}

func Test_Store_Unique_Null(t *testing.T) {
	s := setupUniqueStore(t, setupTable("items", "a TEXT", "b TEXT"), uniqueItemsAB)
	setupCreatedID(t, s, "items", Record{"b": "1"})

	assert.NoError(t, setupCreateError(s, "items", Record{"b": "1"}))
}

func Test_Store_Unique_Update(t *testing.T) {
	cases := []struct {
		name    string
		update  Record
		wantErr bool
	}{
		{name: "an update colliding on one field counts the other with its value", update: Record{"a": "x"}, wantErr: true},
		{name: "the same record rewritten is accepted", update: Record{"a": "y", "b": "1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupUniqueStore(t, setupTable("items", "a TEXT", "b TEXT"), uniqueItemsAB)
			setupCreatedID(t, s, "items", Record{"a": "x", "b": "1"})
			id := setupCreatedID(t, s, "items", Record{"a": "y", "b": "1"})

			err := setupUpdateError(t, s, "items", id, c.update)

			if !c.wantErr {
				require.NoError(t, err)
				return
			}
			requireUniqueProblems(t, err, uniqueProblem("a", "a", "b"))
		})
	}
}

func Test_Store_Unique_Problems(t *testing.T) {
	s := setupUniqueStore(t, setupTable("items", "a TEXT", "b TEXT", "c TEXT", "d TEXT"),
		uniqueItemsAB, "CREATE UNIQUE INDEX items_cd ON items (c, d)")
	setupCreatedID(t, s, "items", Record{"a": "x", "b": "y", "c": "z", "d": "w"})

	err := setupCreateError(s, "items", Record{"a": "x", "b": "y", "c": "z", "d": "w"})

	requireUniqueProblems(t, err, uniqueProblem("a", "a", "b"), uniqueProblem("c", "c", "d"))
}

func Test_Store_Unique_Delete(t *testing.T) {
	const block = `/* amer {"tables":{"items":{"fields":{"parent_id":{"type":"relation","table":"parents","on_delete":"empty"}}}}} */`
	s := setupUniqueStore(t,
		setupTable("parents", "title TEXT"),
		setupTable("items", "parent_id TEXT REFERENCES parents(id)", "c TEXT"),
		"CREATE UNIQUE INDEX items_pc ON items (parent_id, c)",
		block,
	)
	parent := setupCreatedID(t, s, "parents", Record{"title": "p"})
	item := setupCreatedID(t, s, "items", Record{"parent_id": parent, "c": "x"})

	setupDeleteRecord(t, s, "parents", parent)

	assert.Nil(t, setupGet(t, s, "items", item)["parent_id"])
}

func Test_Store_Unique_SQLite(t *testing.T) {
	cases := []struct {
		name   string
		script string
	}{
		{name: "a partial unique index is left to SQLite", script: "CREATE UNIQUE INDEX items_ab ON items (a, b) WHERE a <> 'z'"},
		{name: "a descending unique index is left to SQLite", script: "CREATE UNIQUE INDEX items_ab ON items (a DESC, b)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupUniqueStore(t, setupTable("items", "a TEXT", "b TEXT"), c.script)
			setupCreatedID(t, s, "items", Record{"a": "x", "b": "y"})

			err := setupCreateError(s, "items", Record{"a": "x", "b": "y"})

			require.Error(t, err)
			assert.ErrorIs(t, err, ErrConstraint)
			var invalid *InvalidError
			assert.False(t, errors.As(err, &invalid))
		})
	}
}

func Test_Store_Unique_Field(t *testing.T) {
	s := setupUniqueStore(t, setupTable("items", "d TEXT UNIQUE DEFAULT 'x'"))
	setupCreatedID(t, s, "items", Record{})

	err := setupCreateError(s, "items", Record{})

	var invalid *InvalidError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []schema.Problem{{Path: "d", Code: schema.CodeUnique}}, invalid.Problems)
}

func Test_newUniqueIndex(t *testing.T) {
	cases := []struct {
		name    string
		columns []string
		path    string
	}{
		{name: "the first field of the index is its path", columns: []string{"a", "b"}, path: "a"},
		{name: "the creation date is skipped for the path", columns: []string{"created_at", "p", "c"}, path: "p"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			existing := schema.Existing{Table: &schema.Table{Name: "items"}}

			unique := newUniqueIndex(existing, c.columns)

			assert.Equal(t, c.path, unique.path)
			assert.Equal(t, c.columns, unique.columns)
		})
	}
}
