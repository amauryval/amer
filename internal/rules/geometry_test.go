package rules

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupGeometryView(tb testing.TB, admin bool) *View {
	tb.Helper()
	s := &schema.Schema{Tables: map[string]*schema.Table{
		"items": {
			Name: "items",
			API:  true,
			Fields: []*schema.Field{
				{Name: "title", Type: schema.Text},
				{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
				{Name: "secret", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326},
			},
			Public: &schema.Public{Fields: []string{"title", "g"}, Where: map[string]any{}},
		},
	}}
	v, ok := Read(s, "items", Who{Administrator: admin})
	require.True(tb, ok)
	return v
}

func Test_View_List_geometryFilters(t *testing.T) {
	unknown := func(path string) []schema.Problem { return []schema.Problem{{Path: path, Code: schema.CodeUnknown}} }
	cases := []struct {
		name  string
		query string
		want  []schema.Problem
	}{
		{name: "asked whether it is empty", query: "filter[g][null]=true"},
		{name: "compared", query: "filter[g]=0,0", want: unknown("filter[g]")},
		{name: "ordered", query: "filter[g][lt]=0,0", want: unknown("filter[g][lt]")},
		{name: "among a list", query: "filter[g][in]=0,0", want: unknown("filter[g][in]")},
		{name: "a part of it", query: "filter[g][contains]=0,0", want: unknown("filter[g][contains]")},
		{name: "sorted", query: "sort=g", want: []schema.Problem{{Path: "sort", Code: schema.CodeUnknown}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, problems := setupGeometryView(t, false).List(setupParams(c.query))
			if c.want == nil {
				assert.Nil(t, problems)
				assert.NotNil(t, q)
				return
			}
			assert.Nil(t, q)
			assert.Equal(t, c.want, problems)
		})
	}
}

func Test_View_geometryParam(t *testing.T) {
	reads := map[string]func(*View, url.Values) (*Query, []schema.Problem){
		"list": func(v *View, params url.Values) (*Query, []schema.Problem) { return v.List(params) },
		"one":  func(v *View, params url.Values) (*Query, []schema.Problem) { return v.One("a", params) },
	}
	values := []string{GeometryAsGeoJSON, GeometryAsWKT}
	cases := []struct {
		name    string
		query   string
		wantWKT bool
		want    []schema.Problem
	}{
		{name: "wkt", query: "geometry=wkt", wantWKT: true},
		{name: "geojson", query: "geometry=geojson"},
		{name: "absent", query: ""},
		{name: "another value", query: "geometry=x", want: []schema.Problem{
			{Path: "geometry", Code: schema.CodeValues, Params: map[string]any{"values": values}}}},
	}
	for name, read := range reads {
		for _, c := range cases {
			t.Run(name+" "+c.name, func(t *testing.T) {
				q, problems := read(setupGeometryView(t, false), setupParams(c.query))
				if c.want != nil {
					assert.Nil(t, q)
					assert.Equal(t, c.want, problems)
					return
				}
				require.Nil(t, problems)
				require.NotNil(t, q)
				assert.Equal(t, c.wantWKT, q.WKT)
			})
		}
	}
}

func rowOf(v *View, values map[string]any) []any {
	row := make([]any, len(v.fields))
	for i, field := range v.fields {
		row[i] = values[field.Name]
	}
	return row
}

func Test_View_Record_wkt(t *testing.T) {
	v := setupGeometryView(t, false)
	wkt := v.WritingWKT(true)
	cases := []struct {
		name   string
		values map[string]any
		want   any
	}{
		{name: "a geometry as WKT", values: map[string]any{"title": "x", "g": `{"type":"Point","coordinates":[1,2]}`}, want: "POINT (1 2)"},
		{name: "a null stays null", values: map[string]any{"title": "x", "g": nil}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := rowOf(v, c.values)
			record := wkt.Record(row)

			assert.Equal(t, c.want, record["g"])
			assert.Equal(t, v.Record(row)["title"], record["title"])
		})
	}
}
