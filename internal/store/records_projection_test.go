package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func setupProjectionStore(tb testing.TB) (*Store, map[string]string) {
	tb.Helper()
	s := setupStore(tb, setupChangeOptions(tb))
	setupApply(tb, s, "parents", fieldTitle, setupGeometry("a", "point", 4326))
	setupApply(tb, s, "items", fieldTitle, setupGeometry("a", "point", 4326),
		`{"name":"parent","type":"relation","table":"parents"}`)
	parent := setupCreatedID(tb, s, "parents", Record{"title": "shown", "a": json.RawMessage(boxPoint)})
	ids := map[string]string{"parent": parent}
	ids["x"] = setupCreatedID(tb, s, "items", Record{"title": "x", "a": json.RawMessage(boxFar), "parent": parent})
	setupCreatedID(tb, s, "items", Record{"title": "y"})
	return s, ids
}

func assertProjection(tb testing.TB, projection *schema.Projection, wantSRID, wantGeometries int) {
	tb.Helper()
	if wantSRID == 0 {
		assert.Nil(tb, projection)
		return
	}
	require.NotNil(tb, projection)
	assert.Equal(tb, wantSRID, projection.SRID)
	assert.Len(tb, projection.Geometries, wantGeometries)
}

func Test_Store_List_projection(t *testing.T) {
	cases := []struct {
		name           string
		query          string
		wantSRID       int
		wantGeometries int
	}{
		{name: "the geometries of the records in another projection", query: "srid=3857", wantSRID: 3857, wantGeometries: 1},
		{name: "the geometries of the included records too", query: "srid=3857&include=parent", wantSRID: 3857, wantGeometries: 2},
		{name: "the projection of the field asked, nothing to convert", query: "srid=4326", wantSRID: 4326},
		{name: "no srid, nothing to convert", query: "include=parent"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := setupProjectionStore(t)

			page, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, setupBoxParams(t, c.query))

			require.NoError(t, err)
			assertProjection(t, page.Projection, c.wantSRID, c.wantGeometries)
		})
	}
}

func Test_Store_Find_projection(t *testing.T) {
	cases := []struct {
		name           string
		query          string
		wantSRID       int
		wantGeometries int
	}{
		{name: "the geometry of the record in another projection", query: "srid=3857", wantSRID: 3857, wantGeometries: 1},
		{name: "the geometries of the record and its included one", query: "srid=3857&include=parent", wantSRID: 3857, wantGeometries: 2},
		{name: "the projection of the field asked, nothing to convert", query: "srid=4326", wantSRID: 4326},
		{name: "no srid, nothing to convert", query: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, ids := setupProjectionStore(t)

			item, err := s.Find(context.Background(), "items", ids["x"], rules.Who{Administrator: true}, setupBoxParams(t, c.query))

			require.NoError(t, err)
			assertProjection(t, item.Projection, c.wantSRID, c.wantGeometries)
		})
	}
}
