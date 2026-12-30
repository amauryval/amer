package store

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
)

const (
	boxPoint      = `{"type":"Point","coordinates":[1,1]}`
	boxFar        = `{"type":"Point","coordinates":[50,50]}`
	boxLine       = `{"type":"LineString","coordinates":[[0,0],[4,4]]}`
	boxPolygon    = `{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]],[[2,2],[8,2],[8,8],[2,8],[2,2]]]}`
	boxCollection = `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[20,20]},{"type":"LineString","coordinates":[[30,30],[31,31]]}]}`
	boxEmpty      = `{"type":"GeometryCollection","geometries":[]}`
)

func setupBoxTable(tb testing.TB, fields ...string) *Store {
	tb.Helper()
	s := setupStore(tb, setupChangeOptions(tb))
	setupApply(tb, s, "items", fields...)
	return s
}

func setupBoxItems(tb testing.TB) *Store {
	tb.Helper()
	return setupBoxTable(tb, fieldTitle,
		setupGeometry("a", "point", 4326), setupGeometry("b", "linestring", 4326),
		setupGeometry("c", "polygon", 4326), setupGeometry("d", "geometrycollection", 4326))
}

func setupBoxShapes(tb testing.TB, s *Store) {
	tb.Helper()
	setupCreate(tb, s, "items", Record{"title": "p", "a": json.RawMessage(boxPoint)})
	setupCreate(tb, s, "items", Record{"title": "l", "b": json.RawMessage(boxLine)})
	setupCreate(tb, s, "items", Record{"title": "g", "c": json.RawMessage(boxPolygon)})
	setupCreate(tb, s, "items", Record{"title": "m", "d": json.RawMessage(boxCollection)})
	setupCreate(tb, s, "items", Record{"title": "n"})
	setupCreate(tb, s, "items", Record{"title": "e", "d": json.RawMessage(boxEmpty)})
}

func setupBoxRecords(tb testing.TB, s *Store) {
	tb.Helper()
	setupCreate(tb, s, "items", Record{"title": "q", "a": json.RawMessage(boxPoint), "b": json.RawMessage(boxLine)})
	setupCreate(tb, s, "items", Record{"title": "r", "a": json.RawMessage(boxPoint)})
	setupCreate(tb, s, "items", Record{"title": "s", "a": json.RawMessage(boxFar)})
	setupCreate(tb, s, "items", Record{"title": "t", "b": json.RawMessage(boxLine)})
	setupCreate(tb, s, "items", Record{"title": "u", "a": json.RawMessage(boxPoint), "b": json.RawMessage(boxLine)})
}

func setupBoxParams(tb testing.TB, query string) url.Values {
	tb.Helper()
	params, err := url.ParseQuery(query)
	require.NoError(tb, err)
	return params
}

func setupBoxTitles(tb testing.TB, s *Store, table, query string) string {
	tb.Helper()
	page, err := s.List(context.Background(), table, rules.Who{Administrator: true}, setupBoxParams(tb, query))
	require.NoError(tb, err)
	return setupTitles(page.Items)
}

func Test_Store_BoxIndex_Shapes(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  string
	}{
		{name: "a point found", query: "filter[a][bbox]=0,0,2,2", want: "p"},
		{name: "a point touching a corner", query: "filter[a][bbox]=1,0,2,1", want: "p"},
		{name: "a point outside", query: "filter[a][bbox]=5,5,6,6", want: ""},
		{name: "a line found", query: "filter[b][bbox]=2,2,3,3", want: "l"},
		{name: "a polygon with a hole found by a rectangle in the hole", query: "filter[c][bbox]=4,4,5,5", want: "g"},
		{name: "a polygon found on its edge", query: "filter[c][bbox]=10,0,11,1", want: "g"},
		{name: "a polygon outside", query: "filter[c][bbox]=11,0,12,1", want: ""},
		{name: "a mixed collection found", query: "filter[d][bbox]=25,25,26,26", want: "m"},
		{name: "a mixed collection found on a corner", query: "filter[d][bbox]=20,20,21,21", want: "m"},
		{name: "a null never found", query: "filter[a][bbox]=-100,-100,100,100", want: "p"},
		{name: "an empty collection never found", query: "filter[d][bbox]=-100,-100,100,100", want: "m"},
		{name: "a field holds only its own geometries", query: "filter[b][bbox]=-100,-100,100,100", want: "l"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupBoxItems(t)
			setupBoxShapes(t, s)
			assert.Equal(t, c.want, setupBoxTitles(t, s, "items", c.query))
		})
	}
}

func Test_Store_BoxIndex_Writes(t *testing.T) {
	cases := []struct {
		name string
		act  func(tb testing.TB, s *Store, id string)
		want string
	}{
		{name: "a create", want: "qp", act: func(tb testing.TB, s *Store, _ string) {
			setupCreate(tb, s, "items", Record{"title": "q", "a": json.RawMessage(boxPoint)})
		}},
		{name: "an update moving it out", want: "", act: func(tb testing.TB, s *Store, id string) {
			setupUpdate(tb, s, "items", id, Record{"a": json.RawMessage(boxFar)})
		}},
		{name: "an update moving another in", want: "qp", act: func(tb testing.TB, s *Store, _ string) {
			other := setupCreatedID(tb, s, "items", Record{"title": "q", "a": json.RawMessage(boxFar)})
			setupUpdate(tb, s, "items", other, Record{"a": json.RawMessage(boxPoint)})
		}},
		{name: "an update to null", want: "", act: func(tb testing.TB, s *Store, id string) {
			setupUpdate(tb, s, "items", id, Record{"a": nil})
		}},
		{name: "a delete", want: "", act: func(tb testing.TB, s *Store, id string) {
			setupDeleteRecord(tb, s, "items", id)
		}},
		{name: "a write rolled back", want: "p", act: func(tb testing.TB, s *Store, _ string) {
			refused := errors.New("refused")
			require.ErrorIs(tb, s.Write(context.Background(), func(tx *Tx) error {
				if _, err := tx.Create("items", Record{"title": "q", "a": json.RawMessage(boxPoint)}); err != nil {
					return err
				}
				return refused
			}), refused)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupBoxItems(t)
			id := setupCreatedID(t, s, "items", Record{"title": "p", "a": json.RawMessage(boxPoint)})
			c.act(t, s, id)
			assert.Equal(t, c.want, setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
		})
	}
}

func Test_Store_BoxIndex_Cascade(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "parents", fieldTitle)
	setupApply(t, s, "items", fieldTitle, setupGeometry("a", "point", 4326), rebuildParent)
	parent := setupCreatedID(t, s, "parents", Record{"title": "p"})
	setupCreate(t, s, "items", Record{"title": "p", "a": json.RawMessage(boxPoint), "parent": parent})
	assert.Equal(t, "p", setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
	setupDeleteRecord(t, s, "parents", parent)
	assert.Equal(t, "", setupBoxTitles(t, s, "items", "filter[a][bbox]=0,0,2,2"))
}

func Test_Store_BoxIndex_Query(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  string
	}{
		{name: "the box alone", query: "filter[a][bbox]=0,0,2,2", want: "urq"},
		{name: "joined with another filter", query: "filter[a][bbox]=0,0,2,2&filter[b][null]=false", want: "uq"},
		{name: "sorted", query: "filter[a][bbox]=0,0,2,2&sort=title", want: "qru"},
		{name: "joined and sorted", query: "filter[a][bbox]=0,0,2,2&filter[b][null]=false&sort=title", want: "qu"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupBoxItems(t)
			setupBoxRecords(t, s)
			assert.Equal(t, c.want, setupBoxTitles(t, s, "items", c.query))
		})
	}
}

func Test_Store_BoxIndex_Pages(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  string
	}{
		{name: "the box, page by page", query: "filter[a][bbox]=0,0,2,2", want: "urq"},
		{name: "joined and sorted, page by page", query: "filter[a][bbox]=0,0,2,2&filter[b][null]=false&sort=title", want: "qu"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupBoxItems(t)
			setupBoxRecords(t, s)
			assert.Equal(t, c.want, setupWalk(t, s, true, setupBoxParams(t, c.query), 10))
		})
	}
}
