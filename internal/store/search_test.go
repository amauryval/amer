package store

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const searchDefinition = `{"fields":[{"name":"title","type":"text"},{"name":"body","type":"text"},` +
	`{"name":"n","type":"integer"},{"name":"secret","type":"text"}],"api":true,` +
	`"public":{"fields":["title","body","n"]}}`

type searched struct {
	pondGarden, split, other, hidden string
}

func setupSearchStore(tb testing.TB) *Store {
	tb.Helper()
	s := setupStore(tb, setupOptions(tb.TempDir()))
	decoded, err := schema.DecodeDefinition([]byte(searchDefinition))
	require.NoError(tb, err)
	_, version := s.Current()
	_, err = s.Change(context.Background(), SchemaChange{Change: schema.Change{Table: "searched", Put: decoded},
		Version: version})
	require.NoError(tb, err)
	return s
}

func setupSearched(tb testing.TB, s *Store) searched {
	tb.Helper()
	var fx searched
	setupWrite(tb, s, func(tx *Tx) error {
		create := func(values Record) (string, error) {
			record, err := tx.Create("searched", values)
			if err != nil {
				return "", err
			}
			return record[columnID].(string), nil
		}
		var err error
		if fx.pondGarden, err = create(Record{"title": "pond garden", "body": "x", "n": 1}); err != nil {
			return err
		}
		if fx.split, err = create(Record{"title": "pond", "body": "garden", "n": 1}); err != nil {
			return err
		}
		if fx.other, err = create(Record{"title": "other", "n": 2}); err != nil {
			return err
		}
		fx.hidden, err = create(Record{"title": "t", "secret": "hidden word", "n": 1})
		return err
	})
	return fx
}

func searchedIDs(page Page) []string {
	ids := make([]string, len(page.Items))
	for i, item := range page.Items {
		ids[i] = item[columnID].(string)
	}
	return ids
}

func Test_Store_Search(t *testing.T) {
	s := setupSearchStore(t)
	fx := setupSearched(t, s)
	admin, visitor := rules.Who{Administrator: true}, rules.Who{}
	cases := []struct {
		name   string
		who    rules.Who
		search string
		want   []string
	}{
		{name: "every word, in any text", who: admin, search: "pond garden", want: []string{fx.pondGarden, fx.split}},
		{name: "capitals", who: admin, search: "POND", want: []string{fx.pondGarden, fx.split}},
		{name: "a word of a text left empty", who: admin, search: "other", want: []string{fx.other}},
		{name: "a blank search", who: admin, search: "", want: []string{fx.pondGarden, fx.split, fx.other, fx.hidden}},
		{name: "a word of a text hidden from a visitor", who: visitor, search: "hidden", want: []string{}},
		{name: "a word of a text the administrator reads", who: admin, search: "hidden", want: []string{fx.hidden}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page, err := s.List(context.Background(), "searched", c.who, url.Values{"search": {c.search}})

			require.NoError(t, err)
			assert.ElementsMatch(t, c.want, searchedIDs(page))
		})
	}
}

func Test_Store_Search_paged(t *testing.T) {
	s := setupSearchStore(t)
	fx := setupSearched(t, s)
	params := url.Values{"search": {"pond"}, "filter[n]": {"1"}, "limit": {"1"}}

	first, err := s.List(context.Background(), "searched", rules.Who{Administrator: true}, params)
	require.NoError(t, err)
	require.NotNil(t, first.Next)
	params.Set("cursor", *first.Next)
	second, err := s.List(context.Background(), "searched", rules.Who{Administrator: true}, params)

	require.NoError(t, err)
	assert.Nil(t, second.Next)
	assert.ElementsMatch(t, []string{fx.pondGarden, fx.split}, append(searchedIDs(first), searchedIDs(second)...))
}
