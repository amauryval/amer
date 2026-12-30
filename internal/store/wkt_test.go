package store

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
)

func setupWKTStore(tb testing.TB) (*Store, string, string) {
	tb.Helper()
	s := setupBoxTable(tb, fieldTitle, setupGeometry("a", "point", 4326), setupGeometry("b", "point", 4326))
	empty := setupCreatedID(tb, s, "items", Record{"title": "q"})
	filled := setupCreatedID(tb, s, "items", Record{"title": "p", "a": json.RawMessage(boxPoint), "b": json.RawMessage(boxFar)})
	return s, filled, empty
}

func Test_Store_WKT_List(t *testing.T) {
	cases := []struct {
		name  string
		index int
		field string
		want  any
	}{
		{name: "a geometry of a record", index: 0, field: "a", want: "POINT (1 1)"},
		{name: "another geometry of a record", index: 0, field: "b", want: "POINT (50 50)"},
		{name: "an empty field", index: 1, field: "a", want: nil},
	}
	s, _, _ := setupWKTStore(t)
	page, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, url.Values{"geometry": {"wkt"}})
	require.NoError(t, err)
	require.Len(t, page.Items, 2)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, page.Items[c.index][c.field])
		})
	}
}

func Test_Store_WKT_Find(t *testing.T) {
	s, filled, empty := setupWKTStore(t)
	cases := []struct {
		name string
		id   string
		want any
	}{
		{name: "a geometry of one record", id: filled, want: "POINT (1 1)"},
		{name: "an empty field of one record", id: empty, want: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			item, err := s.Find(context.Background(), "items", c.id, rules.Who{Administrator: true},
				url.Values{"geometry": {"wkt"}})
			require.NoError(t, err)
			assert.Equal(t, c.want, item.Item["a"])
		})
	}
}

func Test_Store_WKT_Included(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "parents", fieldTitle, setupGeometry("a", "point", 4326))
	setupApply(t, s, "items", fieldTitle, rebuildParent)
	parent := setupCreatedID(t, s, "parents", Record{"title": "x", "a": json.RawMessage(boxFar)})
	setupCreate(t, s, "items", Record{"title": "p", "parent": parent})
	page, err := s.List(context.Background(), "items", rules.Who{Administrator: true},
		url.Values{"include": {"parent"}, "geometry": {"wkt"}})
	require.NoError(t, err)
	assert.Equal(t, "POINT (50 50)", page.Included["parents"][parent]["a"])
}
