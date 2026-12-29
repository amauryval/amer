package versions

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	searchThingsDefinition = `{"fields":[{"name":"heading","type":"text"},{"name":"secret","type":"text"},` +
		`{"name":"n","type":"integer"}],"api":true}`
	searchCountsDefinition = `{"fields":[{"name":"n","type":"integer"}],"api":true}`
)

var (
	shop = schema.VersionContent{On: true, Tables: []schema.VersionTable{{Name: "things", Table: "things",
		Allows: schema.Operations(), Fields: []schema.VersionField{{Name: "title", Field: "heading"},
			{Name: "n", Field: "n"}}}}}
	nums = schema.VersionContent{On: true, Tables: []schema.VersionTable{{Name: "counts", Table: "counts",
		Allows: schema.Operations(), Fields: []schema.VersionField{{Name: "n", Field: "n"}}}}}
)

func setupSearchFixture(tb testing.TB, s *store.Store) {
	tb.Helper()
	setupTable(tb, s, "things", searchThingsDefinition)
	setupTable(tb, s, "counts", searchCountsDefinition)
	setupCreate(tb, s, "things", store.Record{"heading": "pond", "secret": "hidden word", "n": 1})
	setupCreate(tb, s, "counts", store.Record{"n": 1})
	setupChange(tb, s, schema.Change{API: &schema.VersionChange{Allows: map[string][]string{
		"things": {schema.OpRead},
	}}})
	setupChange(tb, s, schema.Change{API: &schema.VersionChange{API: "shop", Create: true, Put: &shop}})
	setupChange(tb, s, schema.Change{API: &schema.VersionChange{API: "nums", Create: true, Put: &nums}})
}

func Test_Access_SearchServed(t *testing.T) {
	cases := []struct {
		name   string
		api    string
		table  string
		params url.Values
		count  int
	}{
		{name: "a word of a served text", api: "shop", table: "things", params: url.Values{"search": {"pond"}}, count: 1},
		{name: "a word of a text left out", api: "shop", table: "things", params: url.Values{"search": {"hidden"}}},
		{name: "search_in by the served name", api: "shop", table: "things",
			params: url.Values{"search": {"pond"}, "search_in": {"title"}}, count: 1},
		{name: "a restricted main searches all its texts", table: "things",
			params: url.Values{"search": {"hidden"}}, count: 1},
		{name: "a restricted main searches a text by its name", table: "things",
			params: url.Values{"search": {"hidden"}, "search_in": {"secret"}}, count: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			setupSearchFixture(t, s)

			page, err := setupAt(s, c.api, "").List(context.Background(), c.table, admin, c.params)

			require.NoError(t, err)
			assert.Len(t, page.Items, c.count)
		})
	}
}

func Test_Access_SearchRefused(t *testing.T) {
	cases := []struct {
		name   string
		api    string
		table  string
		params url.Values
		want   []schema.Problem
	}{
		{name: "search_in by the real name", api: "shop", table: "things", params: url.Values{"search_in": {"heading"}},
			want: []schema.Problem{{Path: rules.ParamSearchIn, Code: schema.CodeUnknown}}},
		{name: "search_in by a text left out", api: "shop", table: "things", params: url.Values{"search_in": {"secret"}},
			want: []schema.Problem{{Path: rules.ParamSearchIn, Code: schema.CodeUnknown}}},
		{name: "search of a version serving no text", api: "nums", table: "counts", params: url.Values{"search": {"1"}},
			want: []schema.Problem{{Path: rules.ParamSearch, Code: schema.CodeUnknown}}},
		{name: "search_in of a version serving no text", api: "nums", table: "counts", params: url.Values{"search_in": {"n"}},
			want: []schema.Problem{{Path: rules.ParamSearchIn, Code: schema.CodeUnknown}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			setupSearchFixture(t, s)

			_, err := setupAt(s, c.api, "").List(context.Background(), c.table, admin, c.params)

			require.Error(t, err)
			assert.Equal(t, c.want, setupProblemsOf(t, err))
		})
	}
}
