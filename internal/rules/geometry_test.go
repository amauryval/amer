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
	cases := []struct {
		name  string
		query string
		want  []schema.Problem
	}{
		{name: "asked whether it is empty", query: "filter[g][null]=true"},
		{name: "compared", query: "filter[g]=0,0", want: unknownAt("filter[g]")},
		{name: "ordered", query: "filter[g][lt]=0,0", want: unknownAt("filter[g][lt]")},
		{name: "among a list", query: "filter[g][in]=0,0", want: unknownAt("filter[g][in]")},
		{name: "a part of it", query: "filter[g][contains]=0,0", want: unknownAt("filter[g][contains]")},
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

var viewReads = map[string]func(*View, url.Values) (*Query, []schema.Problem){
	"list": func(v *View, params url.Values) (*Query, []schema.Problem) { return v.List(params) },
	"one":  func(v *View, params url.Values) (*Query, []schema.Problem) { return v.One("a", params) },
}

func Test_View_geometryParam(t *testing.T) {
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
	for name, read := range viewReads {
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

func setupShapes(tb testing.TB, who Who, public []string, shapes ...*schema.Field) *View {
	tb.Helper()
	s := &schema.Schema{Tables: map[string]*schema.Table{
		"items": {Name: "items", API: true, Fields: shapes, Public: &schema.Public{Fields: public, Where: map[string]any{}}},
	}}
	v, ok := Read(s, "items", who)
	require.True(tb, ok)
	return v
}

func Test_View_srid(t *testing.T) {
	typeProblem := []schema.Problem{{Path: "srid", Code: schema.CodeType, Params: map[string]any{"type": "integer"}}}
	cases := []struct {
		name     string
		query    string
		wantSRID int
		want     []schema.Problem
	}{
		{name: "a code", query: "srid=2154", wantSRID: 2154},
		{name: "absent", query: ""},
		{name: "not a number", query: "srid=abc", want: typeProblem},
		{name: "a decimal", query: "srid=1.5", want: typeProblem},
		{name: "zero", query: "srid=0", want: []schema.Problem{{Path: "srid", Code: schema.CodeMin, Params: map[string]any{"min": 1.0}}}},
		{name: "beyond the most", query: "srid=1000000",
			want: []schema.Problem{{Path: "srid", Code: schema.CodeMax, Params: map[string]any{"max": 999999.0}}}},
	}
	for name, read := range viewReads {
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
				if c.wantSRID == 0 {
					assert.Nil(t, q.Projection)
					return
				}
				require.NotNil(t, q.Projection)
				assert.Equal(t, c.wantSRID, q.Projection.SRID)
			})
		}
	}
}

func Test_View_Projecting(t *testing.T) {
	title := &schema.Field{Name: "title", Type: schema.Text}
	g := &schema.Field{Name: "g", Type: schema.Geometry, Shape: schema.PointShape, SRID: 4326}
	h := &schema.Field{Name: "h", Type: schema.Geometry, Shape: schema.PointShape, SRID: 2154}
	cases := []struct {
		name   string
		admin  bool
		fields []*schema.Field
		public []string
		srid   int
		want   bool
	}{
		{name: "a visible field of another code", fields: []*schema.Field{g}, public: []string{"g"}, srid: 2154, want: true},
		{name: "a visible field of the same code", fields: []*schema.Field{g}, public: []string{"g"}, srid: 4326},
		{name: "a hidden field of another code", fields: []*schema.Field{g, h}, public: []string{"g"}, srid: 4326},
		{name: "a field of another code shown to the administrator", admin: true, fields: []*schema.Field{g, h},
			public: []string{"g"}, srid: 4326, want: true},
		{name: "no geometry", fields: []*schema.Field{title}, public: []string{"title"}, srid: 2154},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := setupShapes(t, Who{Administrator: c.admin}, c.public, c.fields...)
			to := &schema.Projection{SRID: c.srid}

			v.Projecting(to)

			assert.Equal(t, c.want, to.Needed)
		})
	}
}

func Test_View_Record_srid(t *testing.T) {
	cases := []struct {
		name     string
		srid     int
		stored   any
		wantFrom int
	}{
		{name: "a field of the projection asked keeps its stored value", srid: 4326, stored: `{"type":"Point","coordinates":[1,2]}`},
		{name: "a field of another projection is given to convert", srid: 2154, stored: `{"type":"Point","coordinates":[1,2]}`, wantFrom: 4326},
		{name: "a null stays null", srid: 2154},
	}
	v := setupGeometryView(t, false)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := rowOf(v, map[string]any{"title": "x", "g": c.stored})

			record := v.Projecting(&schema.Projection{SRID: c.srid}).Record(row)

			if c.wantFrom == 0 {
				assert.Equal(t, v.Record(row)["g"], record["g"])
				return
			}
			converted, ok := record["g"].(*schema.Projected)
			require.True(t, ok)
			assert.Equal(t, c.wantFrom, converted.From)
		})
	}
}
