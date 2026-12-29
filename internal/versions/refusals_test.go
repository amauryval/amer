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

type fakeSource struct {
	states []*schema.Schema
	calls  int
}

func (f *fakeSource) Current() (*schema.Schema, int) {
	state := f.states[min(f.calls, len(f.states)-1)]
	f.calls++
	return state, f.calls
}

type fakeRecords struct {
	answered bool
	tables   []string
}

func (f *fakeRecords) List(_ context.Context, table string, _ rules.Who, _ url.Values) (store.Page, error) {
	f.tables = append(f.tables, table)
	if !f.answered {
		f.answered = true
		return store.Page{}, store.ErrSchemaMoved
	}
	return store.Page{Items: []store.Record{{"id": "a"}}}, nil
}

func (f *fakeRecords) Find(context.Context, string, string, rules.Who, url.Values) (store.Item, error) {
	return store.Item{}, nil
}

func setupProblemsOf(tb testing.TB, err error) []schema.Problem {
	tb.Helper()
	var invalid *store.InvalidError
	require.ErrorAs(tb, err, &invalid)
	return invalid.Problems
}

func Test_Access_Moved(t *testing.T) {
	before := &schema.Schema{LastVersion: 1, Versions: []schema.Version{{Name: "v1", VersionContent: schema.VersionContent{On: true,
		Tables: []schema.VersionTable{{Name: "a", Table: "things",
			Fields: []schema.VersionField{{Name: "title", Field: "heading"}}}}}}}}
	after := &schema.Schema{LastVersion: 1, Versions: []schema.Version{{Name: "v1", VersionContent: schema.VersionContent{On: true,
		Tables: []schema.VersionTable{
			{Name: "a", Table: "other", Fields: []schema.VersionField{{Name: "title", Field: "name"}}},
			{Name: "b", Table: "things", Fields: []schema.VersionField{{Name: "title", Field: "heading"}}},
		}}}}}
	source := &fakeSource{states: []*schema.Schema{before, after}}
	records := &fakeRecords{}

	page, err := Access{Version: "v1", Source: source, Records: records}.List(context.Background(), "a", admin, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"things", "other"}, records.tables)
	assert.Equal(t, 2, source.calls)
	assert.Equal(t, []store.Record{{"id": "a"}}, page.Items)
}

func Test_Access_RealNamesRefused(t *testing.T) {
	cases := []struct {
		name     string
		call     func(Access) error
		wantErr  error
		wantPath string
	}{
		{name: "the real name of a table", call: func(a Access) error {
			_, err := a.List(context.Background(), "things", admin, nil)
			return err
		}, wantErr: store.ErrNotFound},
		{name: "a real field in a filter", call: func(a Access) error {
			_, err := a.List(context.Background(), "a", admin, url.Values{"filter[heading]": {"first"}})
			return err
		}, wantPath: "filter[heading]"},
		{name: "a field left out in a filter", call: func(a Access) error {
			_, err := a.List(context.Background(), "a", admin, url.Values{"filter[secret]": {"s1"}})
			return err
		}, wantPath: "filter[secret]"},
		{name: "a real field in a sort", call: func(a Access) error {
			_, err := a.List(context.Background(), "a", admin, url.Values{"sort": {"heading"}})
			return err
		}, wantPath: "sort"},
		{name: "a relation to a table not served, included", call: func(a Access) error {
			_, err := a.List(context.Background(), "a", admin, url.Values{"include": {"owner"}})
			return err
		}, wantPath: "include"},
		{name: "a real field in a write", call: func(a Access) error {
			_, err := a.Apply(context.Background(), admin, []store.Write{{Op: store.Create, Table: "a",
				Values: store.Record{"heading": "x"}}})
			return err
		}, wantPath: "heading"},
		{name: "a field left out in a write", call: func(a Access) error {
			_, err := a.Apply(context.Background(), admin, []store.Write{{Op: store.Create, Table: "a",
				Values: store.Record{"secret": "x"}}})
			return err
		}, wantPath: "secret"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			setupSetting(t, s)

			err := c.call(setupAccess(s, "v1"))

			if c.wantErr != nil {
				require.ErrorIs(t, err, c.wantErr)
				return
			}
			problems := setupProblemsOf(t, err)
			require.Len(t, problems, 1)
			assert.Equal(t, c.wantPath, problems[0].Path)
			assert.Equal(t, schema.CodeUnknown, problems[0].Code)
		})
	}
}

func Test_Access_Refusals(t *testing.T) {
	cases := []struct {
		name       string
		write      store.Write
		wantPath   string
		wantCode   string
		wantParams map[string]any
	}{
		{name: "a required field left out", write: store.Write{Op: store.Create, Table: "p",
			Values: store.Record{"label": "x"}}, wantPath: "nick", wantCode: schema.CodeRequired},
		{name: "a relation to a record missing", write: store.Write{Op: store.Create, Table: "a",
			Values: store.Record{"title": "x", "parent": "missing"}}, wantPath: "parent",
			wantCode: schema.CodeUnknownRecord, wantParams: map[string]any{"table": "a"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t)
			setupSetting(t, s)

			_, err := setupAccess(s, "v1").Apply(context.Background(), admin, []store.Write{c.write})

			problems := setupProblemsOf(t, err)
			require.Len(t, problems, 1)
			assert.Equal(t, c.wantPath, problems[0].Path)
			assert.Equal(t, c.wantCode, problems[0].Code)
			for key, want := range c.wantParams {
				assert.Equal(t, want, problems[0].Params[key])
			}
		})
	}
}

func Test_Access_Unique(t *testing.T) {
	s := setupStore(t)
	fx := setupSetting(t, s)

	_, err := setupAccess(s, "v1").Apply(context.Background(), admin, []store.Write{{Op: store.Create, Table: "a",
		Values: store.Record{"title": "first", "owner": fx.owner}}})

	problems := setupProblemsOf(t, err)
	require.Len(t, problems, 1)
	assert.Equal(t, "title", problems[0].Path)
	assert.Equal(t, schema.CodeUnique, problems[0].Code)
	assert.Equal(t, []string{"title", "owner"}, problems[0].Params["fields"])
}

func Test_Access_Conflict(t *testing.T) {
	s := setupStore(t)
	fx := setupSetting(t, s)

	_, err := setupAccess(s, "v1").Apply(context.Background(), admin, []store.Write{{Op: store.Update, Table: "a",
		ID: fx.first, Version: 99, Values: store.Record{"title": "renamed"}}})

	var conflict *store.ConflictError
	require.ErrorAs(t, err, &conflict)
	assert.Equal(t, "first", conflict.Current["title"])
	assertServed(t, conflict.Current)
}

func Test_Access_Referenced(t *testing.T) {
	s := setupStore(t)
	fx := setupSetting(t, s)

	_, err := setupAccess(s, "v1").Apply(context.Background(), admin, []store.Write{{Op: store.Delete, Table: "a",
		ID: fx.first, Version: setupVersionOf(t, s, "things", fx.first)}})

	var referenced *store.ReferencedError
	require.ErrorAs(t, err, &referenced)
	assert.Equal(t, "a", referenced.Table)
	assert.Equal(t, "parent", referenced.Field)
}

func Test_Access_HookRefusal(t *testing.T) {
	refuse := store.Hook{Table: "things", Before: func(_ *store.Tx, c *store.Change) error {
		if c.After["heading"] == "refused" {
			return &store.Refusal{Code: "refused", Params: map[string]any{"field": "heading"}}
		}
		return nil
	}}
	dir := t.TempDir()
	first := setupStoreIn(t, dir)
	setupSetting(t, first)
	require.NoError(t, first.Close())
	s := setupStoreIn(t, dir, refuse)

	_, err := setupAccess(s, "v1").Apply(context.Background(), admin, []store.Write{{Op: store.Create, Table: "a",
		Values: store.Record{"title": "refused"}}})

	var refusal *store.Refusal
	require.ErrorAs(t, err, &refusal)
	assert.Equal(t, "refused", refusal.Code)
	assert.Equal(t, map[string]any{"field": "heading"}, refusal.Params)
}

type freezing struct {
	tb    testing.TB
	s     *store.Store
	calls int
}

func (f *freezing) Current() (*schema.Schema, int) {
	f.calls++
	current, version := f.s.Current()
	if f.calls == 1 {
		setupFreeze(f.tb, f.s)
	}
	return current, version
}

func setupFreeze(tb testing.TB, s *store.Store) {
	tb.Helper()
	require.Equal(tb, "v1", setupCreateVersion(tb, s))
	setupVersion(tb, s, "v1", schema.VersionContent{On: true, Tables: []schema.VersionTable{{Name: "things",
		Table: "things", Allows: schema.Operations(), Fields: []schema.VersionField{{Name: "title", Field: "heading"}}}}})
}

func Test_Access_Current(t *testing.T) {
	s := setupStore(t)
	setupTables(t, s)
	setupRecords(t, s)

	page, err := setupAccess(s, "v1").List(context.Background(), "things", admin, url.Values{"sort": {"heading"}})

	require.NoError(t, err)
	assert.Equal(t, []string{"first", "second"}, setupValues(page.Items, "heading"))
	assert.Equal(t, "s1", page.Items[0]["secret"])
}

func Test_Access_Frozen(t *testing.T) {
	s := setupStore(t)
	setupTables(t, s)
	setupRecords(t, s)
	source := &freezing{tb: t, s: s}

	page, err := Access{Version: "v1", Source: source, Records: s, Writes: s}.List(context.Background(), "things",
		admin, nil)

	require.NoError(t, err)
	assert.Equal(t, 2, source.calls)
	assert.ElementsMatch(t, []string{"first", "second"}, setupValues(page.Items, "title"))
	for _, record := range page.Items {
		assertServed(t, record)
	}
}
