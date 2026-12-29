package store

import (
	"context"
	"maps"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	firstFile   = "20260101-120000_first.sql"
	nextFile    = "20260102-120000_next.sql"
	itemsRules  = `/* amer {"tables":{"items":{"fields":{"a":{"type":"text"}}}}} */`
	indexScript = "CREATE INDEX items_a ON items (a);"
)

var (
	itemsScript = setupTable("items", "a TEXT") + ";\n" + itemsRules
	libScript   = setupTable("lib_items", "title TEXT") + ";\n" +
		`/* amer {"tables":{"lib_items":{"api":true,"public":{"fields":["title"]}}}} */`
	libSeries = setupComponent("lib", libScript)
)

type projectWriter struct {
	files fstest.MapFS
}

func (w projectWriter) Write(name string, content []byte) error {
	w.files[name] = &fstest.MapFile{Data: content}
	return nil
}

func (w projectWriter) Remove(name string) error {
	delete(w.files, name)
	return nil
}

func (w projectWriter) Replace(removed []string, name string, content []byte) error {
	for _, old := range removed {
		delete(w.files, old)
	}
	return w.Write(name, content)
}

func setupMigrationFiles(scripts map[string]string) fstest.MapFS {
	files := fstest.MapFS{}
	for name, script := range scripts {
		files[name] = &fstest.MapFile{Data: []byte(script)}
	}
	return files
}

func setupProjectOptions(dir string, migrations Migrations, series ...Series) Options {
	opts := setupOptions(dir, series...)
	opts.Migrations = migrations
	return opts
}

func setupProjectSteps(dir string, first, next map[string]string, series ...Series) (Options, Options) {
	both := maps.Clone(first)
	maps.Copy(both, next)
	return setupProjectOptions(dir, Migrations{Files: setupMigrationFiles(first)}, series...),
		setupProjectOptions(dir, Migrations{Files: setupMigrationFiles(both)}, series...)
}

func setupRefusal(tb testing.TB, opts Options, file, reason string) {
	tb.Helper()
	_, err := Open(context.Background(), opts)
	var refusal *MigrationError
	require.ErrorAs(tb, err, &refusal)
	assert.Equal(tb, file, refusal.File)
	assert.ErrorContains(tb, err, reason)
}

func setupStartName(tb testing.TB, files fstest.MapFS) string {
	tb.Helper()
	names := slices.Sorted(maps.Keys(files))
	require.Len(tb, names, 1)
	return names[0]
}

func Test_Store_Project_Names(t *testing.T) {
	cases := []struct {
		name        string
		file        string
		wantErr     string
		wantVersion int
	}{
		{name: "a name with its time and title", file: "20260101-120000_items.sql", wantVersion: 1},
		{name: "a name with no time", file: "items.sql", wantErr: "named 20060102-150405_title.sql"},
		{name: "a name with capitals", file: "20260101-120000_Items.sql", wantErr: "named 20060102-150405_title.sql"},
		{name: "a time that is no date", file: "20261301-120000_items.sql", wantErr: "named 20060102-150405_title.sql"},
		{name: "a name with no title", file: "20260101-120000_.sql", wantErr: "named 20060102-150405_title.sql"},
		{name: "another extension is ignored", file: "20260101-120000_items.txt", wantVersion: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupProjectOptions(t.TempDir(), Migrations{Files: setupMigrationFiles(map[string]string{c.file: itemsScript})})
			if c.wantErr != "" {
				setupRefusal(t, opts, c.file, c.wantErr)
				return
			}
			assert.Equal(t, c.wantVersion, setupVersion(t, setupStore(t, opts)))
		})
	}
}

func Test_Store_Project_Steps(t *testing.T) {
	create := setupTable("items", "a TEXT")
	cases := []struct {
		name    string
		script  string
		wantErr string
	}{
		{name: "a separator line splits the steps", script: create + ";\n-- amer: step\nnonsense;", wantErr: "step 2"},
		{name: "a separator after code on its line does not split", script: create + "; -- amer: step\nnonsense;", wantErr: "step 1"},
		{name: "a separator inside a string does not split",
			script: create + ";\n" + setupTable("notes", "a TEXT DEFAULT 'x\n-- amer: step\ny'") + ";"},
		{name: "a separator inside a block comment does not split",
			script: create + ";\n/* x\n-- amer: step\n*/\n" + setupTable("notes", "a TEXT") + ";"},
		{name: "an unknown key of the amer block is refused", script: create + `; /* amer {"unknown":1} */`, wantErr: "unknown field"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupProjectOptions(t.TempDir(), Migrations{Files: setupMigrationFiles(map[string]string{firstFile: c.script})})
			if c.wantErr != "" {
				setupRefusal(t, opts, firstFile, c.wantErr)
				return
			}
			setupStore(t, opts)
		})
	}
}
