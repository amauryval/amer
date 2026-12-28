package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

const (
	fileCover = `{"name":"cover","type":"file"}`
	tagsList  = `{"name":"tags","type":"relations","table":"parents"}`
)

func setupFileItems(tb testing.TB) (*Store, string, string, string) {
	tb.Helper()
	s := setupStore(tb, setupChangeOptions(tb))
	setupApply(tb, s, "parents", fieldTitle)
	setupApply(tb, s, "items", fieldTitle, fieldNumber, fileCover, tagsList)
	parent := setupCreatedID(tb, s, "parents", Record{"title": "p"})
	file := setupFile(tb, s, admin, false)
	item := setupCreatedID(tb, s, "items", Record{"title": "a", "cover": file, "tags": []string{parent}})
	return s, item, file, parent
}

func setupIndexed(tb testing.TB, s *Store, table, column string) int {
	tb.Helper()
	return setupCount(tb, s, "SELECT count(*) FROM pragma_index_list('"+table+"') AS l, "+
		"pragma_index_info(l.name) AS i WHERE i.name = '"+column+"'")
}

func setupKept(tb testing.TB, s *Store, table, item, parent, file, column string) {
	tb.Helper()
	got := setupGet(tb, s, table, item)
	assert.Equal(tb, "a", got["title"])
	assert.Equal(tb, []string{parent}, got["tags"])
	assert.Equal(tb, file, got[column])
}

func Test_Store_Change_FileIndexes(t *testing.T) {
	cases := []struct {
		name   string
		change func(tb testing.TB, s *Store) SchemaChange
		table  string
		column string
	}{
		{name: "a field renamed", table: "items", column: "photo", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPutJSON(tb, setupVersion(tb, s), "items",
				`{"fields":[`+fieldTitle+`,`+fieldNumber+`,{"was":"cover","name":"photo","type":"file"},`+tagsList+`]}`)
		}},
		{name: "a table renamed", table: "things", column: "cover", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPutJSON(tb, setupVersion(tb, s), "things",
				`{"was":"items","fields":[`+fieldTitle+`,`+fieldNumber+`,`+fileCover+`,`+tagsList+`]}`)
		}},
		{name: "a type change of another field", table: "items", column: "cover", change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPutJSON(tb, setupVersion(tb, s), "items",
				`{"fields":[`+fieldTitle+`,{"name":"n","type":"decimal"},`+fileCover+`,`+tagsList+`]}`)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, item, file, parent := setupFileItems(t)
			require.Equal(t, 1, setupIndexed(t, s, "items", "cover"))

			setupChanged(t, s, c.change(t, s))

			assert.Equal(t, 1, setupIndexed(t, s, c.table, c.column))
			assert.Empty(t, setupDescribed(t, s).Tables[c.table].Indexes)
			setupKept(t, s, c.table, item, parent, file, c.column)
		})
	}
}

func Test_Store_Change_FileIndexList(t *testing.T) {
	s, item, file, parent := setupFileItems(t)

	setupApply(t, s, "items", fieldTitle, fieldNumber, `{"name":"cover","type":"files"}`, tagsList)

	assert.Positive(t, setupIndexed(t, s, schema.LinkTable("items", "cover"), "target"))
	assert.Equal(t, []string{file}, setupGet(t, s, "items", item)["cover"])
	assert.Equal(t, []string{parent}, setupGet(t, s, "items", item)["tags"])

	setupApply(t, s, "items", fieldTitle, fieldNumber, fileCover, tagsList)

	assert.Equal(t, 1, setupIndexed(t, s, "items", "cover"))
	setupKept(t, s, "items", item, parent, file, "cover")
}

func Test_Store_Change_FileIndexDropped(t *testing.T) {
	s, _, _, _ := setupFileItems(t)

	setupChanged(t, s, setupDrop(setupVersion(t, s), "items"))

	assert.Equal(t, 0, setupCount(t, s, "SELECT count(*) FROM sqlite_schema WHERE type = 'index' AND substr(name, 1, 6) = '_file_'"))
}

func Test_Store_Change_FileAccept(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "parents", fieldTitle)
	setupApply(t, s, "items", fieldTitle, `{"name":"cover","type":"file","accept":["image/*"]}`,
		`{"name":"docs","type":"files","accept":["image/*"]}`)
	file := setupFile(t, s, admin, false)
	setupCreate(t, s, "items", Record{"title": "a", "cover": file, "docs": []string{file}})
	change := setupPutJSON(t, setupVersion(t, s), "items",
		`{"fields":[`+fieldTitle+`,{"name":"cover","type":"file","accept":["image/jpeg"]},`+
			`{"name":"docs","type":"files","accept":["image/jpeg"]}]}`)

	_, err := s.Change(context.Background(), change)

	var invalid *InvalidError
	require.ErrorAs(t, err, &invalid)
	assert.ElementsMatch(t, []schema.Problem{
		{Path: "fields.cover", Code: schema.CodeAccept, Params: map[string]any{"accept": []string{"image/jpeg"}, "records": 1}},
		{Path: "fields.docs", Code: schema.CodeAccept, Params: map[string]any{"accept": []string{"image/jpeg"}, "records": 1}},
	}, invalid.Problems)
}

func Test_Store_Change_LinkAccept(t *testing.T) {
	cases := []struct {
		name   string
		fields string
		want   map[string]any
	}{
		{name: "an accept withdrawn", fields: `{"name":"cover","type":"file"},{"name":"docs","type":"files"}`,
			want: map[string]any{"records": 1}},
		{name: "an accept narrowed to a family", fields: `{"name":"cover","type":"file","accept":["image/*"]},` +
			`{"name":"docs","type":"files","accept":["image/*"]}`, want: map[string]any{"accept": []string{"image/*"}, "records": 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", fieldTitle, `{"name":"cover","type":"file","accept":["*"]}`,
				`{"name":"docs","type":"files","accept":["*"]}`)
			link := setupSent(t, s, admin, setupNewLink("a.html", false))
			setupCreate(t, s, "items", Record{"title": "a", "cover": link, "docs": []string{link}})
			change := setupPutJSON(t, setupVersion(t, s), "items", `{"fields":[`+fieldTitle+`,`+c.fields+`]}`)

			_, err := s.Change(context.Background(), change)

			var invalid *InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.ElementsMatch(t, []schema.Problem{
				{Path: "fields.cover", Code: schema.CodeAccept, Params: c.want},
				{Path: "fields.docs", Code: schema.CodeAccept, Params: c.want},
			}, invalid.Problems)
		})
	}
}

func Test_Store_Change_FileWidened(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "items", fieldTitle, `{"name":"cover","type":"file","accept":["image/*"]}`)
	file := setupFile(t, s, admin, false)
	setupCreate(t, s, "items", Record{"title": "a", "cover": file})
	change := setupPutJSON(t, setupVersion(t, s), "items", `{"fields":[`+fieldTitle+`,{"name":"cover","type":"file","accept":["*"]}]}`)

	_, err := s.Change(context.Background(), change)

	require.NoError(t, err)
}

func Test_Store_Change_FileComponent(t *testing.T) {
	opts := setupChangeOptions(t)
	opts.Series = []Series{setupComponent("lib", setupTable("lib_items", "title TEXT", "cover TEXT REFERENCES _files(id)"),
		`/* amer {"tables":{"lib_items":{"fields":{"cover":{"type":"file"}}}}} */`)}
	s := setupStore(t, opts)

	assert.Equal(t, 1, setupIndexed(t, s, "lib_items", "cover"))
}

func Test_Store_Change_FileComponentUndescribed(t *testing.T) {
	opts := setupChangeOptions(t)
	opts.Series = []Series{setupComponent("lib", setupTable("lib_items", "title TEXT", "cover TEXT REFERENCES _files(id)"),
		`/* amer {"tables":{"lib_items":{"api":true}}} */`)}
	s := setupStore(t, opts)

	assert.Equal(t, 1, setupCount(t, s, "SELECT count(*) FROM pragma_table_info('lib_items') WHERE name = 'cover'"))
}

func Test_Open_FilesTable(t *testing.T) {
	dir := t.TempDir()
	setupMigrated(t, dir)
	db, err := sql.Open("sqlite", filepath.Join(dir, databaseFile))
	require.NoError(t, err)
	_, err = db.Exec("DROP TABLE _files")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	s := setupStore(t, setupOptions(dir))

	assert.Equal(t, 0, setupCount(t, s, "SELECT count(*) FROM _files"))
}
