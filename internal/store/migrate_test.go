package store

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Migrate_Order(t *testing.T) {
	dir := t.TempDir()
	plugged := []Series{
		setupComponent("b", setupTable("b_one"), setupTable("b_two")),
		setupComponent("a", setupTable("a_one", "b_id TEXT REFERENCES b_one(id)")),
	}
	s := setupStore(t, setupOptions(dir, plugged...))
	status, err := s.Status(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 3, status.SchemaVersion)
	order, err := readStrings(context.Background(), s.readers, "SELECT component || number FROM _migrations ORDER BY rowid")
	require.NoError(t, err)
	assert.Equal(t, []string{"b1", "b2", "a1"}, order)
	require.NoError(t, s.Close())

	reopened, err := setupStore(t, setupOptions(dir, plugged...)).Status(context.Background())
	require.NoError(t, err)
	assert.Equal(t, status.Epoch, reopened.Epoch)
	assert.Equal(t, 3, reopened.SchemaVersion)
}

func Test_Migrate_Accepted(t *testing.T) {
	parents := setupTable("a_parents", "title TEXT")
	cases := []struct {
		name   string
		series []Series
	}{
		{name: "a non-SQL file is ignored", series: []Series{{Component: "a", Files: fstest.MapFS{"0001_step.sql": {Data: []byte(parents)}, "notes.txt": {Data: []byte("/* amer")}}}}},
		{name: "a rules text inside a string literal", series: []Series{setupComponent("a", parents+"; SELECT '/* amer';")}},
		{name: "a rules text inside a line comment", series: []Series{setupComponent("a", "-- /* amer\n"+parents)}},
		{name: "a trigger", series: []Series{setupComponent("a", parents+"; CREATE TRIGGER a_touch AFTER INSERT ON a_parents BEGIN SELECT 1; END;")}},
		{name: "a component table with its prefix", series: []Series{{Component: "a", Files: fstest.MapFS{"0001_step.sql": {Data: []byte(setupTable("a_items"))}}}}},
		{name: "a virtual table without system columns", series: []Series{setupComponent("a", parents+"; CREATE VIRTUAL TABLE a_docs USING fts5(title);")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), c.series...))
			status, err := s.Status(context.Background())
			require.NoError(t, err)
			assert.NotZero(t, status.SchemaVersion)
		})
	}
}

func Test_Migrate_Refused(t *testing.T) {
	parents := setupTable("a_parents", "title TEXT")
	items := setupTable("a_items", "title TEXT")
	const systemTable = "must not create, change or drop what the engine names with the prefix _"
	cases := []struct {
		name    string
		applied []Series
		series  []Series
		want    string
	}{
		{name: "a file modified since applied", applied: []Series{setupComponent("a", items)}, series: []Series{setupComponent("a", setupTable("a_items", "title TEXT NOT NULL"))}, want: "migration 0001_step.sql: modified since it was applied"},
		{name: "an applied file gone", applied: []Series{setupComponent("a", parents, items)}, series: []Series{setupComponent("a", parents)}, want: "migration 0002_step.sql: applied but disappeared"},
		{name: "two files of one number", series: []Series{{Component: "a", Files: fstest.MapFS{"0001_a.sql": {Data: []byte(parents)}, "0001_b.sql": {Data: []byte(items)}}}}, want: "same number as"},
		{name: "a file numbered before the last applied", applied: []Series{{Component: "a", Files: fstest.MapFS{"0002_b.sql": {Data: []byte(items)}}}}, series: []Series{{Component: "a", Files: fstest.MapFS{"0001_a.sql": {Data: []byte(parents)}, "0002_b.sql": {Data: []byte(items)}}}}, want: "migration 0001_a.sql: numbered before the last applied"},
		{name: "a name without a number", series: []Series{{Component: "a", Files: fstest.MapFS{"1_x.sql": {Data: []byte(parents)}}}}, want: "file 1_x.sql"},
		{name: "a number of zero", series: []Series{{Component: "a", Files: fstest.MapFS{"0000_x.sql": {Data: []byte(parents)}}}}, want: "file 0000_x.sql: migrations are numbered from 0001"},
		{name: "a rules comment", series: []Series{setupComponent("a", "/* amer */ "+parents)}, want: "the /* amer block must be the last thing of the file"},
		{name: "a series without a component", series: []Series{{}}, want: `component "": invalid name`},
		{name: "a component named Billing", series: []Series{{Component: "Billing"}}, want: `component "Billing": invalid name`},
		{name: "a component named a-b", series: []Series{{Component: "a-b"}}, want: `component "a-b": invalid name`},
		{name: "a component named 1a", series: []Series{{Component: "1a"}}, want: `component "1a": invalid name`},
		{name: "a component named a_b", series: []Series{{Component: "a_b"}}, want: `component "a_b": invalid name`},
		{name: "a component plugged twice", series: []Series{{Component: "a"}, {Component: "a"}}, want: `component "a": plugged twice`},
		{name: "a component table without its prefix", series: []Series{setupComponent("a", setupTable("items"))}, want: "the tables of this component are named a_"},
		{name: "a migration creating a system table", series: []Series{setupComponent("a", setupTable("_x"))}, want: systemTable},
		{name: "a migration altering a system table", series: []Series{setupComponent("a", "ALTER TABLE _meta ADD COLUMN x TEXT")}, want: systemTable},
		{name: "a migration dropping a system table", series: []Series{setupComponent("a", "DROP TABLE _migrations")}, want: systemTable},
		{name: "a _version not declared INTEGER", series: []Series{setupComponent("a", "CREATE TABLE a_typed (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, _version TEXT NOT NULL)")}, want: "_version must be declared INTEGER"},
		{name: "an index named with the prefix _", series: []Series{setupComponent("a", items, "CREATE INDEX _i ON a_items (title)")}, want: systemTable},
		{name: "a trigger named with the prefix _", series: []Series{setupComponent("a", items, "CREATE TRIGGER _t AFTER INSERT ON a_items BEGIN SELECT 1; END")}, want: systemTable},
		{name: "a view named with the prefix _", series: []Series{setupComponent("a", items, "CREATE VIEW _v AS SELECT title FROM a_items")}, want: systemTable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			setupMigrated(t, dir, c.applied...)
			_, err := Open(context.Background(), setupOptions(dir, c.series...))
			assert.ErrorContains(t, err, c.want)
		})
	}
}

func Test_Migrate_Rollback(t *testing.T) {
	items := setupTable("a_items", "title TEXT")
	const endsTransaction = "a migration must not end its transaction"
	cases := []struct {
		name   string
		series []Series
		want   string
	}{
		{name: "a COMMIT", series: []Series{setupComponent("a", items+"; COMMIT;")}, want: endsTransaction},
		{name: "an END", series: []Series{setupComponent("a", items+"; END;")}, want: endsTransaction},
		{name: "a ROLLBACK", series: []Series{setupComponent("a", items+"; ROLLBACK;")}, want: endsTransaction},
		{name: "a ROLLBACK then a table", series: []Series{setupComponent("a", "ROLLBACK; CREATE TABLE x(a);")}, want: endsTransaction},
		{name: "a ROLLBACK then a BEGIN", series: []Series{setupComponent("a", "ROLLBACK; BEGIN; CREATE TABLE x(a);")}, want: endsTransaction},
		{name: "a later file failing", series: []Series{setupComponent("a", items, "CREATE TABLE broken(")}, want: "migration 0002_step.sql"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			_, err := Open(context.Background(), setupOptions(dir, c.series...))
			assert.ErrorContains(t, err, c.want)
			assertNothingApplied(t, dir)
		})
	}
}

func Test_Migrate_ForeignKeys(t *testing.T) {
	dir := t.TempDir()
	broken := setupTable("a_items", "parent_id TEXT REFERENCES a_parents(id)") +
		"; INSERT INTO a_items (id, created_at, updated_at, _version, parent_id) VALUES ('a', 'x', 'x', 1, 'missing')"
	_, err := Open(context.Background(), setupOptions(dir, setupComponent("a", setupTable("a_parents"), broken)))
	assert.ErrorIs(t, err, ErrConstraint)
	assertNothingApplied(t, dir)
}

func Test_Migrate_PrefixTaken(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupComponent("a", setupTable("a_one"))))
	assert.ErrorContains(t, applyScript(s, setupTable("a_items")), "the prefix a_ belongs to a component")
}

func assertNothingApplied(t *testing.T, dir string) {
	t.Helper()
	s := setupStore(t, setupOptions(dir))
	status, err := s.Status(context.Background())
	require.NoError(t, err)
	assert.Zero(t, status.SchemaVersion)
	assert.Zero(t, setupCount(t, s, "SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND substr(name, 1, 1) <> '_' AND substr(name, 1, 7) <> 'sqlite_'"))
}
