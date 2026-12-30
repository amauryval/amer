package rules

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_View_Tile(t *testing.T) {
	unknown := func(path string) []schema.Problem { return []schema.Problem{{Path: path, Code: schema.CodeUnknown}} }
	cases := []struct {
		name  string
		admin bool
		field string
		query string
		found bool
		want  []schema.Problem
	}{
		{name: "no filter", field: "g", found: true},
		{name: "a bbox", field: "g", query: "filter[g][bbox]=0,0,1,1", found: true},
		{name: "a search", field: "g", query: "search=x", found: true},
		{name: "a bbox and a search", field: "g", query: "filter[g][bbox]=0,0,1,1&search=x", found: true},
		{name: "a hidden field for the administrator", admin: true, field: "secret", found: true},
		{name: "a hidden field for a visitor", field: "secret"},
		{name: "an absent field", field: "nope"},
		{name: "a text field", field: "title"},
		{name: "sort refused", field: "g", query: "sort=title", found: true, want: unknown("sort")},
		{name: "limit refused", field: "g", query: "limit=5", found: true, want: unknown("limit")},
		{name: "cursor refused", field: "g", query: "cursor=abc", found: true, want: unknown("cursor")},
		{name: "include refused", field: "g", query: "include=x", found: true, want: unknown("include")},
		{name: "geometry refused", field: "g", query: "geometry=g", found: true, want: unknown("geometry")},
		{name: "as refused", field: "g", query: "as=admin", found: true, want: unknown("as")},
		{name: "an unknown name refused", field: "g", query: "nope=1", found: true, want: unknown("nope")},
		{name: "a bbox on a text field refused", field: "g", query: "filter[title][bbox]=0,0,1,1", found: true,
			want: unknown("filter[title][bbox]")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems, found := setupGeometryView(t, c.admin).Tile(c.field, setupParams(c.query))

			assert.Equal(t, c.found, found)
			if !c.found || c.want != nil {
				assert.Nil(t, q)
				assert.Equal(t, c.want, problems)
				return
			}
			require.Nil(t, problems)
			require.NotNil(t, q)
			assert.Equal(t, 4326, q.SRID)
		})
	}
}

func Test_View_Tile_Key(t *testing.T) {
	cases := []struct {
		name   string
		first  string
		second string
		same   bool
	}{
		{name: "the same filters in another order", first: "filter[g][bbox]=0,0,1,1&search=x", second: "search=x&filter[g][bbox]=0,0,1,1", same: true},
		{name: "the same search", first: "search=x", second: "search=x", same: true},
		{name: "other bbox", first: "filter[g][bbox]=0,0,1,1", second: "filter[g][bbox]=0,0,2,2"},
		{name: "a search and none", first: "search=x", second: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			view := setupGeometryView(t, false)
			first, _, _ := view.Tile("g", setupParams(c.first))
			second, _, _ := view.Tile("g", setupParams(c.second))
			require.NotNil(t, first)
			require.NotNil(t, second)

			if c.same {
				assert.Equal(t, first.Key, second.Key)
				return
			}
			assert.NotEqual(t, first.Key, second.Key)
		})
	}
}

func Test_TileQuery_Extent(t *testing.T) {
	cases := []struct {
		name         string
		query        string
		wantFiltered bool
	}{
		{name: "no condition reads the index alone"},
		{name: "a bbox filter", query: "filter[g][bbox]=0,0,1,1", wantFiltered: true},
		{name: "a search", query: "search=x", wantFiltered: true},
		{name: "a bbox filter and a search", query: "filter[g][bbox]=0,0,1,1&search=x", wantFiltered: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems, found := setupGeometryView(t, false).Tile("g", setupParams(c.query))
			require.True(t, found)
			require.Nil(t, problems)

			statement := q.Extent()

			assert.Contains(t, statement.SQL, "count(*)")
			assert.Contains(t, statement.SQL, schema.BoxTable("items", "g"))
			assert.Equal(t, c.wantFiltered, strings.Contains(statement.SQL, "EXISTS"))
			assert.Equal(t, c.wantFiltered, len(statement.Args) > 0)
		})
	}
}

func Test_TileQuery_Statement(t *testing.T) {
	area := &schema.Box{XMin: 0, XMax: 2, YMin: 0, YMax: 3}
	cases := []struct {
		name       string
		window     schema.Window
		wantMerged bool
		wantArgs   []any
	}{
		{name: "no pixel merges none", window: schema.Window{Area: area}, wantArgs: []any{0.0, 2.0, 0.0, 3.0}},
		{name: "a pixel merges by cell", window: schema.Window{Area: area, PixelX: 1, PixelY: 1}, wantMerged: true,
			wantArgs: []any{0.0, 2.0, 0.0, 3.0, 1.0, 1.0, 2.0, 2.0, 0.0, 2.0, 0.0, 3.0, 1.0, 1.0}},
		{name: "everything with a pixel", window: schema.Window{PixelX: 1, PixelY: 1}, wantMerged: true,
			wantArgs: []any{1.0, 1.0, 2.0, 2.0, 1.0, 1.0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems, found := setupGeometryView(t, false).Tile("g", setupParams(""))
			require.True(t, found)
			require.Nil(t, problems)

			statement := q.Statement(c.window)

			assert.Contains(t, statement.SQL, schema.BoxTable("items", "g"))
			assert.Equal(t, c.wantMerged, strings.Contains(statement.SQL, "GROUP BY"))
			assert.Equal(t, c.wantMerged, strings.Contains(statement.SQL, "UNION ALL"))
			assert.Equal(t, c.wantArgs, statement.Args)
		})
	}
}
