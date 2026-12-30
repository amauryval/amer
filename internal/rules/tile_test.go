package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func unknownAt(path string) []schema.Problem {
	return []schema.Problem{{Path: path, Code: schema.CodeUnknown}}
}

func namesOf(fields []*schema.Field) []string {
	var names []string
	for _, field := range fields {
		names = append(names, field.Name)
	}
	return names
}

func setupTileView(tb testing.TB, who Who) *View {
	tb.Helper()
	s := &schema.Schema{Tables: map[string]*schema.Table{
		"items": {
			Name: "items",
			API:  true,
			Fields: []*schema.Field{
				{Name: "title", Type: schema.Text},
				{Name: "count", Type: schema.Integer},
				{Name: "price", Type: schema.Decimal},
				{Name: "open", Type: schema.Boolean},
				{Name: "day", Type: schema.Date},
				{Name: "at", Type: schema.Instant},
				{Name: "link", Type: schema.Relation, Target: "items"},
				{Name: "links", Type: schema.Relations, Target: "items"},
				{Name: "doc", Type: schema.JSON},
				{Name: "file", Type: schema.File},
				{Name: "files", Type: schema.Files},
				{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
				{Name: "h", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
				{Name: "secret", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
			},
			Public: &schema.Public{
				Fields: []string{"title", "count", "price", "open", "day", "at", "link", "links", "doc", "file", "files", "g", "h"},
				Where:  map[string]any{"open": true},
			},
			Roles: map[string]schema.Right{"reader": schema.RightRead},
		},
	}}
	v, ok := Read(s, "items", who)
	require.True(tb, ok)
	return v
}

type tileRead struct {
	who   Who
	field string
	query string
}

func setupTile(tb testing.TB, r tileRead) *TileQuery {
	tb.Helper()
	q, problems, found := setupTileView(tb, r.who).Tile(r.field, setupParams(r.query))
	require.True(tb, found)
	require.Nil(tb, problems)
	return q
}

func Test_View_Tile(t *testing.T) {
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
		{name: "sort refused", field: "g", query: "sort=title", found: true, want: unknownAt("sort")},
		{name: "limit refused", field: "g", query: "limit=5", found: true, want: unknownAt("limit")},
		{name: "cursor refused", field: "g", query: "cursor=abc", found: true, want: unknownAt("cursor")},
		{name: "include refused", field: "g", query: "include=x", found: true, want: unknownAt("include")},
		{name: "geometry refused", field: "g", query: "geometry=g", found: true, want: unknownAt("geometry")},
		{name: "as refused", field: "g", query: "as=admin", found: true, want: unknownAt("as")},
		{name: "an unknown name refused", field: "g", query: "nope=1", found: true, want: unknownAt("nope")},
		{name: "a bbox on a text field refused", field: "g", query: "filter[title][bbox]=0,0,1,1", found: true,
			want: unknownAt("filter[title][bbox]")},
		{name: "a filter on a hidden field refused", field: "g", query: "filter[secret][bbox]=0,0,1,1", found: true,
			want: unknownAt("filter[secret][bbox]")},
		{name: "a search on a hidden field refused", field: "g", query: "search=x&search_in=secret", found: true,
			want: unknownAt("search_in")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems, found := setupTileView(t, Who{Administrator: c.admin}).Tile(c.field, setupParams(c.query))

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
	reader := Who{ID: "a", Roles: []string{"reader"}}
	cases := []struct {
		name   string
		first  tileRead
		second tileRead
		same   bool
	}{
		{name: "the same filters in another order",
			first:  tileRead{field: "g", query: "filter[g][bbox]=0,0,1,1&search=x"},
			second: tileRead{field: "g", query: "search=x&filter[g][bbox]=0,0,1,1"}, same: true},
		{name: "the same search", first: tileRead{field: "g", query: "search=x"}, second: tileRead{field: "g", query: "search=x"}, same: true},
		{name: "other bbox", first: tileRead{field: "g", query: "filter[g][bbox]=0,0,1,1"},
			second: tileRead{field: "g", query: "filter[g][bbox]=0,0,2,2"}},
		{name: "a search and none", first: tileRead{field: "g", query: "search=x"}, second: tileRead{field: "g"}},
		{name: "other fields", first: tileRead{field: "g", query: "fields=title"}, second: tileRead{field: "g", query: "fields=count"}},
		{name: "a field asked twice is asked once", first: tileRead{field: "g", query: "fields=title"},
			second: tileRead{field: "g", query: "fields=title,title"}, same: true},
		{name: "other geometry field", first: tileRead{field: "g"}, second: tileRead{field: "h"}},
		{name: "a visitor against the administrator", first: tileRead{field: "g"},
			second: tileRead{who: Who{Administrator: true}, field: "g"}},
		{name: "two users whose role gives the table", first: tileRead{who: reader, field: "g"},
			second: tileRead{who: Who{ID: "b"}, field: "g"}},
		{name: "two users with the same role", first: tileRead{who: reader, field: "g"},
			second: tileRead{who: Who{ID: "c", Roles: []string{"reader"}}, field: "g"}, same: true},
		{name: "two visitors", first: tileRead{field: "g"}, second: tileRead{field: "g"}, same: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			first := setupTile(t, c.first)
			second := setupTile(t, c.second)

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

func Test_View_Tile_fields(t *testing.T) {
	cases := []struct {
		name       string
		query      string
		want       []schema.Problem
		wantFields []string
	}{
		{name: "text, number, boolean, date, instant and single relation", query: "fields=title,count,price,open,day,at,link",
			wantFields: []string{"title", "count", "price", "open", "day", "at", "link"}},
		{name: "id skipped", query: "fields=id,title", wantFields: []string{"title"}},
		{name: "a repeated name once", query: "fields=title,title", wantFields: []string{"title"}},
		{name: "none", query: "fields="},
		{name: "absent when not asked", query: ""},
		{name: "a hidden field refused", query: "fields=secret", want: unknownAt("fields")},
		{name: "an absent field refused", query: "fields=nope", want: unknownAt("fields")},
		{name: "json refused", query: "fields=doc", want: unknownAt("fields")},
		{name: "file refused", query: "fields=file", want: unknownAt("fields")},
		{name: "files refused", query: "fields=files", want: unknownAt("fields")},
		{name: "relations refused", query: "fields=links", want: unknownAt("fields")},
		{name: "geometry refused", query: "fields=g", want: unknownAt("fields")},
		{name: "a refused name among others", query: "fields=title,doc,file", want: unknownAt("fields")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems, found := setupTileView(t, Who{}).Tile("g", setupParams(c.query))

			require.True(t, found)
			if c.want != nil {
				assert.Nil(t, q)
				assert.Equal(t, c.want, problems)
				return
			}
			require.Nil(t, problems)
			require.NotNil(t, q)
			assert.Equal(t, c.wantFields, namesOf(q.Properties))
		})
	}
}

func Test_TileQuery_Public(t *testing.T) {
	cases := []struct {
		name       string
		who        Who
		wantPublic bool
	}{
		{name: "a visitor", wantPublic: true},
		{name: "a user whose role gives the table", who: Who{ID: "a", Roles: []string{"reader"}}},
		{name: "the administrator", who: Who{Administrator: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q := setupTile(t, tileRead{who: c.who, field: "g"})

			for _, statement := range []Statement{q.Statement(schema.Window{}), q.Extent()} {
				assert.Equal(t, c.wantPublic, strings.Contains(statement.SQL, schema.Quote("open")+" COLLATE BINARY IS ?"))
				assert.Equal(t, c.wantPublic, slices.Contains(statement.Args, any(true)))
			}
		})
	}
}
