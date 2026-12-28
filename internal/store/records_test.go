package store

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const readRules = `/* amer {"tables":{` +
	`"parents":{"fields":{"shown":{"type":"boolean"}},"api":true,"public":{"fields":["title"],"where":{"shown":true}}},` +
	`"labels":{"api":false},` +
	`"items":{"fields":{"flag":{"type":"boolean"},"doc":{"type":"json"},"at":{"type":"instant"},` +
	`"tags":{"type":"relations","table":"labels"}},"api":true,` +
	`"public":{"fields":["title","n","flag","doc","at","parent_id","tags"],"where":{"state":"open"}}}}} */`

func setupReadStore(tb testing.TB) (*Store, map[string]string) {
	tb.Helper()
	s := setupStore(tb, setupOptions(tb.TempDir(), setupSeries(
		setupTable("parents", "title TEXT", "shown INTEGER", "secret TEXT"),
		setupTable("labels", "title TEXT"),
		setupTable("items", "title TEXT NOT NULL", "n INTEGER", "flag INTEGER", "doc TEXT", "at TEXT", "state TEXT",
			"secret TEXT", "parent_id TEXT REFERENCES parents(id)"),
		"CREATE INDEX items_n ON items(n)", readRules)))
	ids := map[string]string{
		"shown":  setupCreatedID(tb, s, "parents", Record{"title": "shown", "shown": true, "secret": "hidden"}),
		"unseen": setupCreatedID(tb, s, "parents", Record{"title": "unseen", "shown": false, "secret": "hidden"}),
		"x":      setupCreatedID(tb, s, "labels", Record{"title": "x"}),
		"y":      setupCreatedID(tb, s, "labels", Record{"title": "y"}),
	}
	for _, item := range []Record{
		{"title": "a", "n": 2, "flag": true, "doc": map[string]any{"k": []any{1.0}}, "at": "2026-01-02T00:00:00Z", "state": "open", "parent_id": ids["shown"], "tags": []string{ids["y"], ids["x"]}},
		{"title": "b", "flag": false, "at": "2026-01-01T23:59:59Z", "state": "open", "parent_id": ids["unseen"], "tags": []string{ids["x"]}},
		{"title": "c", "n": 1, "state": "closed", "secret": "hidden", "parent_id": ids["shown"]},
		{"title": "d", "n": 2, "state": "open"},
		{"title": "e", "n": 3, "state": "open", "parent_id": ids["shown"]},
	} {
		ids[item["title"].(string)] = setupCreatedID(tb, s, "items", item)
	}
	return s, ids
}

func setupQuery(tb testing.TB, query string, ids map[string]string) url.Values {
	tb.Helper()
	params, err := url.ParseQuery(query)
	require.NoError(tb, err)
	for _, values := range params {
		for i, value := range values {
			if name, named := strings.CutPrefix(value, "id:"); named {
				values[i] = ids[name]
			}
		}
	}
	return params
}

func setupTitles(items []Record) string {
	var titles strings.Builder
	for _, item := range items {
		titles.WriteString(item["title"].(string))
	}
	return titles.String()
}

func setupWalk(t *testing.T, s *Store, admin bool, params url.Values, steps int) string {
	t.Helper()
	var walked strings.Builder
	params.Set("limit", "1")
	for range steps {
		page, err := s.List(context.Background(), "items", rules.Who{Administrator: admin}, params)
		require.NoError(t, err)
		walked.WriteString(setupTitles(page.Items))
		if page.Next == nil {
			return walked.String()
		}
		params.Set("cursor", *page.Next)
	}
	assert.Fail(t, "the walk goes on past its steps")
	return walked.String()
}

func Test_Store_List(t *testing.T) {
	s, ids := setupReadStore(t)
	cases := []struct {
		name  string
		admin bool
		query string
		want  string
	}{
		{name: "the latest first", admin: true, want: "edcba"},
		{name: "a visitor reads what the condition opens", want: "edba"},
		{name: "equal", admin: true, query: "filter[n]=2", want: "da"},
		{name: "different, an empty value included", admin: true, query: "filter[n][ne]=2", want: "ecb"},
		{name: "lower, an empty value left out", admin: true, query: "filter[n][lt]=2", want: "c"},
		{name: "lower or equal", admin: true, query: "filter[n][lte]=2", want: "dca"},
		{name: "greater", admin: true, query: "filter[n][gt]=2", want: "e"},
		{name: "greater or equal", admin: true, query: "filter[n][gte]=2", want: "eda"},
		{name: "one of several", admin: true, query: "filter[n][in]=1&filter[n][in]=3", want: "ec"},
		{name: "empty", admin: true, query: "filter[n][null]=true", want: "b"},
		{name: "not empty", admin: true, query: "filter[n][null]=false", want: "edca"},
		{name: "an empty structured value", admin: true, query: "filter[doc][null]=false", want: "a"},
		{name: "several apply together", admin: true, query: "filter[n]=2&filter[flag]=true", want: "a"},
		{name: "the same one repeated applies each time", admin: true, query: "filter[n][ne]=2&filter[n][ne]=3", want: "cb"},
		{name: "a day is its first instant", admin: true, query: "filter[at][gte]=2026-01-02", want: "a"},
		{name: "a relation", admin: true, query: "filter[parent_id]=id:shown", want: "eca"},
		{name: "who holds a record in a list", admin: true, query: "filter[tags][has]=id:x", want: "ba"},
		{name: "who holds both", admin: true, query: "filter[tags][has]=id:x&filter[tags][has]=id:y", want: "a"},
		{name: "a filter opens nothing to a visitor", query: "filter[n][lte]=2", want: "da"},
		{name: "a value is never SQL", admin: true, query: "filter[title]=" + url.QueryEscape("a' OR '1'='1"), want: ""},
		{name: "sorted, the empty value first", admin: true, query: "sort=n", want: "bcdae"},
		{name: "sorted down, the empty value last", admin: true, query: "sort=-n", want: "edacb"},
		{name: "sorted by two", admin: true, query: "sort=n,title", want: "bcade"},
		{name: "sorted by id", admin: true, query: "sort=id", want: "abcde"},
		{name: "a visitor sorts", query: "sort=-n,title", want: "eadb"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			params := setupQuery(t, c.query, ids)
			page, err := s.List(context.Background(), "items", rules.Who{Administrator: c.admin}, params)
			require.NoError(t, err)
			assert.Equal(t, c.want, setupTitles(page.Items))
			assert.Nil(t, page.Next)
			assert.Nil(t, page.Included)

			assert.Equal(t, c.want, setupWalk(t, s, c.admin, params, len(c.want)+1))
		})
	}
}

func setupContainsStore(tb testing.TB) *Store {
	tb.Helper()
	s := setupStore(tb, setupOptions(tb.TempDir(), setupSeries(
		setupTable("items", "title TEXT"),
		`/* amer {"tables":{"items":{"api":true}}} */`)))
	for _, title := range []string{"Élan vital", "a%b", "a_b", "50%", ""} {
		setupCreatedID(tb, s, "items", Record{"title": title})
	}
	setupCreatedID(tb, s, "items", Record{})
	return s
}

func Test_Store_List_contains(t *testing.T) {
	s := setupContainsStore(t)
	cases := []struct {
		name  string
		query string
		want  string
	}{
		{name: "a lower case part of a capitalised text", query: "filter[title][contains]=élan", want: "Élan vital"},
		{name: "a capital part of a lower case text", query: "filter[title][contains]=ÉLAN", want: "Élan vital"},
		{name: "a capital part of the rest", query: "filter[title][contains]=VITAL", want: "Élan vital"},
		{name: "an accent is a letter", query: "filter[title][contains]=elan"},
		{name: "a percent sign is a character", query: "filter[title][contains]=" + url.QueryEscape("a%b"), want: "a%b"},
		{name: "an underscore is a character", query: "filter[title][contains]=_", want: "a_b"},
		{name: "every part applies", query: "filter[title][contains]=a&filter[title][contains]=" + url.QueryEscape("%"), want: "a%b"},
		{name: "an empty part holds every text, the empty one included", query: "filter[title][contains]=", want: "50%a_ba%bÉlan vital"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			params := setupQuery(t, c.query, nil)
			assert.Equal(t, c.want, setupWalk(t, s, true, params, len(c.want)+1))
		})
	}
}

func Test_Store_List_values(t *testing.T) {
	s, ids := setupReadStore(t)
	cases := []struct {
		name  string
		admin bool
		want  string
	}{
		{name: "a visitor receives the public fields alone", want: `{"id":"` + ids["a"] + `","title":"a","n":2,"flag":true,"doc":{"k":[1]},` +
			`"at":"2026-01-02T00:00:00.000Z","parent_id":"` + ids["shown"] + `","tags":["` + ids["y"] + `","` + ids["x"] + `"]}`},
		{name: "the administrator receives every field", admin: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page, err := s.List(context.Background(), "items", rules.Who{Administrator: c.admin}, url.Values{"filter[title]": {"a"}})
			require.NoError(t, err)
			require.Len(t, page.Items, 1)
			got, err := json.Marshal(page.Items[0])
			require.NoError(t, err)
			if c.admin {
				stored, err := json.Marshal(setupGet(t, s, "items", ids["a"]))
				require.NoError(t, err)
				assert.JSONEq(t, string(stored), string(got))
				return
			}
			assert.JSONEq(t, c.want, string(got))
		})
	}
}

func Test_Store_List_meanwhile(t *testing.T) {
	s, ids := setupReadStore(t)
	params := url.Values{"limit": {"2"}}
	first, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, params)
	require.NoError(t, err)
	require.NotNil(t, first.Next)
	setupCreatedID(t, s, "items", Record{"title": "f"})
	setupDeleteRecord(t, s, "items", ids["d"])
	params.Set("cursor", *first.Next)

	second, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, params)

	require.NoError(t, err)
	assert.Equal(t, "ed", setupTitles(first.Items))
	assert.Equal(t, "cb", setupTitles(second.Items))
}

func Test_Store_List_refused(t *testing.T) {
	s, ids := setupReadStore(t)
	first, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, url.Values{"limit": {"1"}, "sort": {"n"}})
	require.NoError(t, err)
	next := url.QueryEscape(*first.Next)
	cases := []struct {
		name     string
		table    string
		admin    bool
		query    string
		wantPath string
	}{
		{name: "an unknown table", table: "nope", admin: true},
		{name: "a table that is not served, for a visitor", table: "labels"},
		{name: "a hidden field is an unknown one", table: "items", query: "filter[secret]=hidden", wantPath: "filter[secret]"},
		{name: "a contains on a hidden field is an unknown one", table: "items", query: "filter[secret][contains]=hidden", wantPath: "filter[secret][contains]"},
		{name: "the field of the condition is hidden too", table: "items", query: "filter[state]=open", wantPath: "filter[state]"},
		{name: "no sort on a hidden field", table: "items", query: "sort=secret", wantPath: "sort"},
		{name: "no sort on a list", table: "items", admin: true, query: "sort=tags", wantPath: "sort"},
		{name: "a cursor of another sort", table: "items", admin: true, query: "sort=-n&cursor=" + next, wantPath: "cursor"},
		{name: "a cursor of another filter", table: "items", admin: true, query: "sort=n&filter[n]=1&cursor=" + next, wantPath: "cursor"},
		{name: "a cursor of another caller", table: "items", query: "sort=n&cursor=" + next, wantPath: "cursor"},
		{name: "a cursor that is not one", table: "items", query: "cursor=x", wantPath: "cursor"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.List(context.Background(), c.table, rules.Who{Administrator: c.admin}, setupQuery(t, c.query, ids))
			if c.wantPath == "" {
				assert.ErrorIs(t, err, ErrNotFound)
				return
			}
			var invalid *InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, []schema.Problem{{Path: c.wantPath, Code: schema.CodeUnknown}}, invalid.Problems)
		})
	}
}

func Test_Store_List_included(t *testing.T) {
	s, ids := setupReadStore(t)
	cases := []struct {
		name    string
		admin   bool
		include string
		want    map[string][]string
	}{
		{name: "the administrator receives every one", admin: true, include: "parent_id,tags", want: map[string][]string{"parents": {"shown", "unseen"}, "labels": {"x", "y"}}},
		{name: "a visitor receives those they may read", include: "parent_id,tags", want: map[string][]string{"parents": {"shown"}}},
		{name: "nothing they may read", include: "tags", want: map[string][]string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page, err := s.List(context.Background(), "items", rules.Who{Administrator: c.admin}, url.Values{"include": {c.include}})
			require.NoError(t, err)
			got := map[string][]string{}
			for table, records := range page.Included {
				for id, record := range records {
					title := record["title"].(string)
					assert.Equal(t, ids[title], id)
					assert.Equal(t, c.admin && table == "parents", slices.Contains([]any{"hidden"}, record["secret"]))
					got[table] = append(got[table], title)
				}
				slices.Sort(got[table])
			}
			assert.Equal(t, c.want, got)
			assert.NotNil(t, page.Included)
		})
	}
}

func Test_Store_Find(t *testing.T) {
	s, ids := setupReadStore(t)
	cases := []struct {
		name         string
		table        string
		id           string
		admin        bool
		query        string
		wantTitle    string
		wantIncluded int
		wantInvalid  bool
	}{
		{name: "a visitor reads an open record", table: "items", id: ids["a"], wantTitle: "a"},
		{name: "with what it points at", table: "items", id: ids["a"], query: "include=parent_id,tags", wantTitle: "a", wantIncluded: 1},
		{name: "the administrator, with what it points at", table: "items", id: ids["a"], admin: true, query: "include=parent_id,tags", wantTitle: "a", wantIncluded: 2},
		{name: "a record the condition hides", table: "items", id: ids["c"]},
		{name: "the administrator reads it", table: "items", id: ids["c"], admin: true, wantTitle: "c"},
		{name: "an unknown record", table: "items", id: "nope", admin: true},
		{name: "a table that is not served", table: "labels", id: ids["x"]},
		{name: "a filter is refused", table: "items", id: ids["a"], query: "filter[n]=2", wantInvalid: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			item, err := s.Find(context.Background(), c.table, c.id, rules.Who{Administrator: c.admin}, setupQuery(t, c.query, ids))
			if c.wantInvalid {
				var invalid *InvalidError
				assert.ErrorAs(t, err, &invalid)
				return
			}
			if c.wantTitle == "" {
				assert.ErrorIs(t, err, ErrNotFound)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantTitle, item.Item["title"])
			assert.Len(t, item.Included, c.wantIncluded)
		})
	}
}
