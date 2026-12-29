package versions

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	ownersDefinition = `{"fields":[{"name":"name","type":"text"}],"api":true}`
	thingsDefinition = `{"fields":[{"name":"heading","type":"text"},{"name":"secret","type":"text"},` +
		`{"name":"owner","type":"relation","table":"owners"},{"name":"parent","type":"relation","table":"things"}],` +
		`"indexes":[{"fields":["heading","owner"],"unique":true}],"api":true}`
	peopleDefinition = `{"fields":[{"name":"name","type":"text"},{"name":"nick","type":"text","required":true}],` +
		`"api":true}`
)

var (
	admin   = rules.Who{Administrator: true}
	setting = schema.VersionContent{On: true, Tables: []schema.VersionTable{
		{Name: "a", Table: "things", Allows: schema.Operations(), Fields: []schema.VersionField{
			{Name: "title", Field: "heading"}, {Name: "owner", Field: "owner"}, {Name: "parent", Field: "parent"},
		}},
		{Name: "p", Table: "people", Allows: schema.Operations(), Fields: []schema.VersionField{{Name: "label", Field: "name"}}},
	}}
)

type fixture struct {
	owner, first, second string
}

func setupStore(tb testing.TB) *store.Store {
	tb.Helper()
	return setupStoreIn(tb, tb.TempDir())
}

func setupStoreIn(tb testing.TB, dir string, hooks ...store.Hook) *store.Store {
	tb.Helper()
	s, err := store.Open(context.Background(), store.Options{Dir: dir, Hooks: hooks,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	require.NoError(tb, err)
	tb.Cleanup(func() { _ = s.Close() })
	return s
}

func setupCurrent(tb testing.TB, s *store.Store) int {
	tb.Helper()
	_, version := s.Current()
	return version
}

func setupChange(tb testing.TB, s *store.Store, change schema.Change) {
	tb.Helper()
	_, err := s.Change(context.Background(), store.SchemaChange{Change: change, Version: setupCurrent(tb, s)})
	require.NoError(tb, err)
}

func setupTable(tb testing.TB, s *store.Store, table, definition string) {
	tb.Helper()
	decoded, err := schema.DecodeDefinition([]byte(definition))
	require.NoError(tb, err)
	setupChange(tb, s, schema.Change{Table: table, Put: decoded})
}

func setupCreateVersion(tb testing.TB, s *store.Store) string {
	tb.Helper()
	name, _, err := s.CreateVersion(context.Background(), store.SchemaChange{Version: setupCurrent(tb, s),
		Change: schema.Change{API: &schema.VersionChange{}}})
	require.NoError(tb, err)
	return name
}

func setupVersion(tb testing.TB, s *store.Store, name string, content schema.VersionContent) {
	tb.Helper()
	setupChange(tb, s, schema.Change{API: &schema.VersionChange{Name: name, Put: &content}})
}

func setupCreate(tb testing.TB, s *store.Store, table string, values store.Record) string {
	tb.Helper()
	records, err := s.Apply(context.Background(), admin, []store.Write{{Op: store.Create, Table: table, Values: values}})
	require.NoError(tb, err)
	return records[0]["id"].(string)
}

func setupStored(tb testing.TB, s *store.Store, table, id string) store.Record {
	tb.Helper()
	item, err := s.Find(context.Background(), table, id, admin, nil)
	require.NoError(tb, err)
	return item.Item
}

func setupVersionOf(tb testing.TB, s *store.Store, table, id string) int64 {
	tb.Helper()
	return setupStored(tb, s, table, id)[schema.ColumnVersion].(int64)
}

func setupAccess(s *store.Store, version string) Access {
	return Access{Version: version, Source: s, Records: s, Writes: s}
}

func setupTables(tb testing.TB, s *store.Store) {
	tb.Helper()
	setupTable(tb, s, "owners", ownersDefinition)
	setupTable(tb, s, "things", thingsDefinition)
	setupTable(tb, s, "people", peopleDefinition)
}

func setupSetting(tb testing.TB, s *store.Store) fixture {
	tb.Helper()
	setupTables(tb, s)
	require.Equal(tb, "v1", setupCreateVersion(tb, s))
	setupVersion(tb, s, "v1", setting)
	return setupRecords(tb, s)
}

func setupRecords(tb testing.TB, s *store.Store) fixture {
	tb.Helper()
	owner := setupCreate(tb, s, "owners", store.Record{"name": "Ann"})
	first := setupCreate(tb, s, "things", store.Record{"heading": "first", "secret": "s1", "owner": owner})
	second := setupCreate(tb, s, "things", store.Record{"heading": "second", "secret": "s2", "owner": owner,
		"parent": first})
	return fixture{owner: owner, first: first, second: second}
}

func setupCreateWrite() store.Write {
	return store.Write{Op: store.Create, Table: "a", Values: store.Record{"title": "third"}}
}

func setupUpdateWrite(tb testing.TB, s *store.Store, id, title string) store.Write {
	tb.Helper()
	return store.Write{Op: store.Update, Table: "a", ID: id, Version: setupVersionOf(tb, s, "things", id),
		Values: store.Record{"title": title}}
}

func setupValues(records []store.Record, key string) []string {
	values := []string{}
	for _, record := range records {
		values = append(values, record[key].(string))
	}
	return values
}

func setupTitles(records []store.Record) []string {
	return setupValues(records, "title")
}

func assertServed(tb testing.TB, record store.Record) {
	tb.Helper()
	assert.NotContains(tb, record, "secret")
	assert.NotContains(tb, record, "heading")
}

func Test_Access_List(t *testing.T) {
	cases := []struct {
		name       string
		params     url.Values
		wantTitles []string
	}{
		{name: "every record ascending", params: url.Values{"sort": {"title"}}, wantTitles: []string{"first", "second"}},
		{name: "a filter on a served name", params: url.Values{"filter[title]": {"first"}}, wantTitles: []string{"first"}},
		{name: "a sort on a served name, descending", params: url.Values{"sort": {"-title"}}, wantTitles: []string{"second", "first"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			setupSetting(t, s)

			page, err := setupAccess(s, "v1").List(context.Background(), "a", admin, c.params)

			require.NoError(t, err)
			assert.Equal(t, c.wantTitles, setupTitles(page.Items))
			for _, record := range page.Items {
				assertServed(t, record)
			}
		})
	}
}

func Test_Access_List_Cursor(t *testing.T) {
	s := setupStore(t)
	setupSetting(t, s)
	access := setupAccess(s, "v1")

	first, err := access.List(context.Background(), "a", admin, url.Values{"sort": {"title"}, "limit": {"1"}})
	require.NoError(t, err)
	require.NotNil(t, first.Next)
	second, err := access.List(context.Background(), "a", admin,
		url.Values{"sort": {"title"}, "limit": {"1"}, "cursor": {*first.Next}})

	require.NoError(t, err)
	assert.Equal(t, []string{"first"}, setupTitles(first.Items))
	assert.Equal(t, []string{"second"}, setupTitles(second.Items))
	assert.Nil(t, second.Next)
}

func Test_Access_Find(t *testing.T) {
	cases := []struct {
		name         string
		pick         func(fixture) string
		params       url.Values
		wantTitle    string
		wantIncluded string
	}{
		{name: "a record", pick: func(fx fixture) string { return fx.first }, wantTitle: "first"},
		{name: "a record with its relation included", pick: func(fx fixture) string { return fx.second },
			params: url.Values{"include": {"parent"}}, wantTitle: "second", wantIncluded: "first"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			fx := setupSetting(t, s)

			item, err := setupAccess(s, "v1").Find(context.Background(), "a", c.pick(fx), admin, c.params)

			require.NoError(t, err)
			assertServed(t, item.Item)
			assert.Equal(t, c.wantTitle, item.Item["title"])
			if c.wantIncluded != "" {
				parent := item.Included["a"][fx.first]
				assert.Equal(t, c.wantIncluded, parent["title"])
				assertServed(t, parent)
			}
		})
	}
}

func Test_Access_Apply(t *testing.T) {
	cases := []struct {
		name       string
		writes     func(testing.TB, *store.Store, fixture) []store.Write
		wantTitles []string
	}{
		{name: "a record created", writes: func(testing.TB, *store.Store, fixture) []store.Write {
			return []store.Write{setupCreateWrite()}
		}, wantTitles: []string{"third"}},
		{name: "a record updated", writes: func(tb testing.TB, s *store.Store, fx fixture) []store.Write {
			return []store.Write{setupUpdateWrite(tb, s, fx.first, "renamed")}
		}, wantTitles: []string{"renamed"}},
		{name: "several writes", writes: func(tb testing.TB, s *store.Store, fx fixture) []store.Write {
			return []store.Write{setupCreateWrite(), setupUpdateWrite(tb, s, fx.first, "renamed")}
		}, wantTitles: []string{"third", "renamed"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			fx := setupSetting(t, s)

			records, err := setupAccess(s, "v1").Apply(context.Background(), admin, c.writes(t, s, fx))

			require.NoError(t, err)
			assert.Equal(t, c.wantTitles, setupTitles(records))
			for _, record := range records {
				assertServed(t, record)
				stored := setupStored(t, s, "things", record["id"].(string))
				assert.Equal(t, record["title"], stored["heading"])
			}
		})
	}
}

func Test_Access_Delete(t *testing.T) {
	s := setupStore(t)
	fx := setupSetting(t, s)

	_, err := setupAccess(s, "v1").Apply(context.Background(), admin, []store.Write{{Op: store.Delete, Table: "a",
		ID: fx.second, Version: setupVersionOf(t, s, "things", fx.second)}})

	require.NoError(t, err)
	_, err = s.Find(context.Background(), "things", fx.second, admin, nil)
	assert.ErrorIs(t, err, store.ErrNotFound)
}

func Test_Access_UnknownVersion(t *testing.T) {
	cases := []struct {
		name    string
		version string
	}{
		{name: "a version that does not exist", version: "v9"},
		{name: "a version switched off", version: "v2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			fx := setupSetting(t, s)
			setupCreateVersion(t, s)
			setupVersion(t, s, "v2", schema.VersionContent{Tables: setting.Tables})
			access := setupAccess(s, c.version)

			_, err := access.List(context.Background(), "a", admin, nil)
			assert.ErrorIs(t, err, store.ErrNotFound)
			_, err = access.Find(context.Background(), "a", fx.first, admin, nil)
			assert.ErrorIs(t, err, store.ErrNotFound)
		})
	}
}
