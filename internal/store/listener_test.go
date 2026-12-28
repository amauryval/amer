package store

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const listenedRules = `/* amer {"tables":{"items":{"fields":{"published":{"type":"boolean"},` +
	`"parent_id":{"type":"relation","table":"parents","on_delete":"cascade"},` +
	`"other_id":{"type":"relation","table":"parents","on_delete":"empty"}},` +
	`"api":true,"public":{"fields":["title","parent_id","other_id"],"where":{"published":true}}}}} */`

type listenerSpy struct {
	calls   []string
	written []map[string]bool
	changed [][]string
}

func (l *listenerSpy) Written(tables map[string]bool) {
	l.calls = append(l.calls, "written")
	l.written = append(l.written, tables)
}

func (l *listenerSpy) Changed(tables []string) {
	l.calls = append(l.calls, "changed")
	l.changed = append(l.changed, tables)
}

func setupListenedSeries() Series {
	return setupSeries(
		setupTable("parents", "title TEXT"),
		setupTable("items", "title TEXT", "published INTEGER", "parent_id TEXT REFERENCES parents(id)", "other_id TEXT REFERENCES parents(id)"),
		listenedRules,
	)
}

func setupListened(t *testing.T, spy *listenerSpy, hooks ...Hook) *Store {
	t.Helper()
	opts := setupOptions(t.TempDir(), setupListenedSeries())
	opts.Hooks = hooks
	opts.Listener = spy
	return setupStore(t, opts)
}

func setupChangeListened(t *testing.T, spy *listenerSpy) *Store {
	t.Helper()
	opts := setupChangeOptions(t)
	opts.Listener = spy
	return setupStore(t, opts)
}

func setupCreating(values Record) func(*Tx, string) error {
	return func(tx *Tx, _ string) error {
		_, err := tx.Create("items", values)
		return err
	}
}

func setupUpdating(values Record) func(*Tx, string) error {
	return func(tx *Tx, id string) error {
		_, err := tx.Update("items", id, 0, values)
		return err
	}
}

func setupDeleting() func(*Tx, string) error {
	return func(tx *Tx, id string) error {
		return tx.Delete("items", id, 0)
	}
}

func setupNested(ignore bool) func(*Tx, *Change) error {
	return func(tx *Tx, _ *Change) error {
		_, err := tx.Create("parents", Record{"title": "side"})
		if ignore {
			return nil
		}
		return err
	}
}

func Test_Listener_Written(t *testing.T) {
	cases := []struct {
		name      string
		published bool
		write     func(*Tx, string) error
		want      bool
	}{
		{name: "a created record shown", write: setupCreating(Record{"title": "b", "published": true}), want: true},
		{name: "a created draft", write: setupCreating(Record{"title": "b", "published": false})},
		{name: "an update of a shown field", published: true, write: setupUpdating(Record{"title": "c"}), want: true},
		{name: "an update of a draft", write: setupUpdating(Record{"title": "c"})},
		{name: "an update making it shown", write: setupUpdating(Record{"published": true}), want: true},
		{name: "an update making it a draft", published: true, write: setupUpdating(Record{"published": false}), want: true},
		{name: "a delete of a shown record", published: true, write: setupDeleting(), want: true},
		{name: "a delete of a draft", write: setupDeleting()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &listenerSpy{}
			s := setupListened(t, spy)
			id := setupCreatedID(t, s, "items", Record{"title": "a", "published": c.published})
			before := len(spy.written)

			setupWrite(t, s, func(tx *Tx) error { return c.write(tx, id) })

			assert.Equal(t, []map[string]bool{{"items": c.want}}, spy.written[before:])
		})
	}
}

func Test_Listener_Relations(t *testing.T) {
	cases := []struct {
		name  string
		field string
	}{
		{name: "a cascade delete", field: "parent_id"},
		{name: "a withdrawal of an on_delete empty relation", field: "other_id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &listenerSpy{}
			s := setupListened(t, spy)
			parent := setupCreatedID(t, s, "parents", Record{"title": "p"})
			setupCreatedID(t, s, "items", Record{"title": "a", "published": true, c.field: parent})
			before := len(spy.written)

			setupWrite(t, s, func(tx *Tx) error { return tx.Delete("parents", parent, 0) })

			assert.Equal(t, []map[string]bool{{"parents": false, "items": true}}, spy.written[before:])
		})
	}
}

func Test_Listener_Transaction(t *testing.T) {
	cases := []struct {
		name      string
		published []bool
		want      bool
	}{
		{name: "two drafts", published: []bool{false, false}},
		{name: "a draft then a shown record", published: []bool{false, true}, want: true},
		{name: "a shown record then a draft", published: []bool{true, false}, want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &listenerSpy{}
			s := setupListened(t, spy)

			setupWrite(t, s, func(tx *Tx) error {
				for _, published := range c.published {
					if _, err := tx.Create("items", Record{"title": "a", "published": published}); err != nil {
						return err
					}
				}
				return nil
			})

			assert.Equal(t, []map[string]bool{{"items": c.want}}, spy.written)
		})
	}
}

func Test_Listener_Nested(t *testing.T) {
	refuse := Hook{Table: "parents", Before: func(*Tx, *Change) error { return errors.New("refused") }}
	cases := []struct {
		name   string
		ignore bool
		refuse bool
		want   map[string]bool
	}{
		{name: "a nested write of a before hook", want: map[string]bool{"items": true, "parents": false}},
		{name: "a refused nested write the hook ignores", ignore: true, refuse: true, want: map[string]bool{"items": true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &listenerSpy{}
			hooks := []Hook{{Table: "items", Before: setupNested(c.ignore)}}
			if c.refuse {
				hooks = append(hooks, refuse)
			}
			s := setupListened(t, spy, hooks...)

			setupCreatedID(t, s, "items", Record{"title": "a", "published": true})

			assert.Equal(t, []map[string]bool{c.want}, spy.written)
		})
	}
}

func Test_Listener_Failed(t *testing.T) {
	spy := &listenerSpy{}
	s := setupListened(t, spy)

	err := s.Write(context.Background(), func(tx *Tx) error {
		if _, err := tx.Create("items", Record{"title": "a", "published": true}); err != nil {
			return err
		}
		return errors.New("stop")
	})

	require.Error(t, err)
	assert.Empty(t, spy.calls)
}

func Test_Listener_Order(t *testing.T) {
	spy := &listenerSpy{}
	s := setupListened(t, spy, Hook{Table: "items", After: func(context.Context, Change) error {
		spy.calls = append(spy.calls, "after")
		return nil
	}})

	setupCreatedID(t, s, "items", Record{"title": "a"})

	assert.Equal(t, []string{"written", "after"}, spy.calls)
}

func Test_Listener_Changed(t *testing.T) {
	cases := []struct {
		name   string
		change func(testing.TB, *Store) SchemaChange
		want   [][]string
	}{
		{name: "a table changed", want: [][]string{{"items"}}, change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPut(tb, setupVersion(tb, s), "items", fieldTitle, fieldNumber)
		}},
		{name: "a rename", want: [][]string{{"items", "things"}}, change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPutJSON(tb, setupVersion(tb, s), "things", `{"was":"items","fields":[`+fieldTitle+`]}`)
		}},
		{name: "a drop", want: [][]string{{"items"}}, change: func(tb testing.TB, s *Store) SchemaChange {
			return setupDrop(setupVersion(tb, s), "items")
		}},
		{name: "a change of nothing", want: [][]string{}, change: func(tb testing.TB, s *Store) SchemaChange {
			return setupPut(tb, setupVersion(tb, s), "items", fieldTitle)
		}},
		{name: "a change of a function", want: [][]string{}, change: func(tb testing.TB, s *Store) SchemaChange {
			return SchemaChange{Change: schema.Change{Function: "f", Access: schema.FunctionAccess{Public: true}}, Version: setupVersion(tb, s)}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &listenerSpy{}
			s := setupChangeListened(t, spy)
			setupApply(t, s, "items", fieldTitle)
			before := len(spy.changed)

			setupChanged(t, s, c.change(t, s))

			assert.Equal(t, c.want, spy.changed[before:])
		})
	}
}

func Test_Listener_Plan(t *testing.T) {
	spy := &listenerSpy{}
	s := setupChangeListened(t, spy)
	setupApply(t, s, "items", fieldTitle)

	setupPlanned(t, s, setupDrop(setupVersion(t, s), "items"))

	assert.Len(t, spy.changed, 1)
}

func Test_Listener_Collation(t *testing.T) {
	spy := &listenerSpy{}
	opts := setupOptions(t.TempDir(), setupComponent("lib",
		setupTable("lib_items", "title TEXT COLLATE NOCASE"),
		`/* amer {"tables":{"lib_items":{"api":true,"public":{"fields":["title"],"where":{"title":"a"}}}}} */`))
	opts.Listener = spy
	s := setupStore(t, opts)

	setupCreatedID(t, s, "lib_items", Record{"title": "A"})
	page, err := s.List(context.Background(), "lib_items", rules.Who{}, nil)
	require.NoError(t, err)
	assert.Empty(t, page.Items)
	assert.Equal(t, []map[string]bool{{"lib_items": false}}, spy.written)

	setupCreatedID(t, s, "lib_items", Record{"title": "a"})
	page, err = s.List(context.Background(), "lib_items", rules.Who{}, nil)
	require.NoError(t, err)
	assert.Len(t, page.Items, 1)
	assert.Equal(t, []map[string]bool{{"lib_items": false}, {"lib_items": true}}, spy.written)
}
