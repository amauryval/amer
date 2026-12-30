package schema

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupProjected(t *testing.T, stored string, wkt bool) *Projected {
	t.Helper()
	g := (&Projection{SRID: 2154}).Add(stored, 4326, wkt).(*Projected)
	_, ok := g.Positions()
	require.True(t, ok)
	return g
}

func Test_ParseSRID(t *testing.T) {
	typeProblem := &Problem{Code: CodeType, Params: map[string]any{"type": "integer"}}
	cases := []struct {
		name        string
		text        string
		want        int
		wantProblem *Problem
	}{
		{name: "a code", text: "4326", want: 4326},
		{name: "the least", text: "1", want: 1},
		{name: "the most", text: "999999", want: 999999},
		{name: "letters", text: "abc", wantProblem: typeProblem},
		{name: "a decimal", text: "1.5", wantProblem: typeProblem},
		{name: "zero", text: "0", wantProblem: &Problem{Code: CodeMin, Params: map[string]any{"min": 1.0}}},
		{name: "beyond the most", text: "1000000", wantProblem: &Problem{Code: CodeMax, Params: map[string]any{"max": 999999.0}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, problem := ParseSRID(c.text)

			assert.Equal(t, c.want, got)
			assert.Equal(t, c.wantProblem, problem)
		})
	}
}

func Test_Projected_Positions(t *testing.T) {
	cases := []struct {
		name   string
		stored string
		want   [][2]float64
		wantOK bool
	}{
		{name: "a point", stored: `{"type":"Point","coordinates":[2.35,48.85]}`, want: [][2]float64{{2.35, 48.85}}, wantOK: true},
		{name: "a line with altitudes", stored: `{"type":"LineString","coordinates":[[1,2,3],[4,5,6]]}`,
			want: [][2]float64{{1, 2}, {4, 5}}, wantOK: true},
		{name: "a collection", stored: `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,2]},` +
			`{"type":"LineString","coordinates":[[3,4],[5,6]]}]}`, want: [][2]float64{{1, 2}, {3, 4}, {5, 6}}, wantOK: true},
		{name: "an empty collection", stored: `{"type":"GeometryCollection","geometries":[]}`, wantOK: true},
		{name: "what is no geometry", stored: "x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := (&Projection{SRID: 2154}).Add(c.stored, 4326, false).(*Projected)

			got, ok := g.Positions()

			assert.Equal(t, c.wantOK, ok)
			assert.Equal(t, c.want, got)
		})
	}
}

func Test_Projected_Write(t *testing.T) {
	point := `{"type":"Point","coordinates":[2.35,48.85]}`
	mixed := `{"type":"LineString","coordinates":[[1,2],[3,4,5]]}`
	cases := []struct {
		name      string
		stored    string
		wkt       bool
		positions [][2]float64
		decimals  int
		want      string
	}{
		{name: "trailing zeros trimmed", stored: point, positions: [][2]float64{{2, 48.5}}, decimals: 9,
			want: `{"type":"Point","coordinates":[2,48.5]}`},
		{name: "rounded to the decimals asked", stored: point, positions: [][2]float64{{1.23456789012, 2.00000000049}}, decimals: 9,
			want: `{"type":"Point","coordinates":[1.23456789,2]}`},
		{name: "no minus zero", stored: point, positions: [][2]float64{{-0.0000001, 0}}, decimals: 3,
			want: `{"type":"Point","coordinates":[0,0]}`},
		{name: "an altitude as received", stored: `{"type":"Point","coordinates":[1,2,35.50]}`, positions: [][2]float64{{3, 4}}, decimals: 3,
			want: `{"type":"Point","coordinates":[3,4,35.50]}`},
		{name: "mixed altitudes", stored: mixed, positions: [][2]float64{{1.5, 2}, {3.5, 4}}, decimals: 3,
			want: `{"type":"LineString","coordinates":[[1.5,2],[3.5,4,5]]}`},
		{name: "WKT without Z when mixed", stored: mixed, wkt: true, positions: [][2]float64{{1.5, 2}, {3.5, 4}}, decimals: 3,
			want: `"LINESTRING (1.5 2, 3.5 4)"`},
		{name: "WKT with Z when all have one", stored: `{"type":"Point","coordinates":[1,2,35.50]}`, wkt: true,
			positions: [][2]float64{{3, 4}}, decimals: 3, want: `"POINT Z (3 4 35.50)"`},
		{name: "a collection of its parts", stored: `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,2]},` +
			`{"type":"LineString","coordinates":[[3,4],[5,6]]}]}`, positions: [][2]float64{{10, 20}, {30, 40}, {50, 60}},
			want: `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[10,20]},` +
				`{"type":"LineString","coordinates":[[30,40],[50,60]]}]}`},
		{name: "an empty collection unchanged", stored: `{"type":"GeometryCollection","geometries":[]}`,
			want: `{"type":"GeometryCollection","geometries":[]}`},
		{name: "a position not finite", stored: point, positions: [][2]float64{{math.NaN(), 2}}, decimals: 3, want: "null"},
		{name: "a position infinite", stored: point, positions: [][2]float64{{1, math.Inf(1)}}, decimals: 3, want: "null"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := setupProjected(t, c.stored, c.wkt)

			require.NoError(t, g.Write(c.positions, c.decimals))
			got, err := g.MarshalJSON()

			require.NoError(t, err)
			assert.Equal(t, c.want, string(got))
		})
	}
}

func Test_Projected_MarshalJSON(t *testing.T) {
	cases := []struct {
		name  string
		write bool
		want  string
	}{
		{name: "a geometry not converted is null", want: "null"},
		{name: "a geometry converted", write: true, want: `{"type":"Point","coordinates":[1,2]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := setupProjected(t, `{"type":"Point","coordinates":[1,2]}`, false)
			if c.write {
				require.NoError(t, g.Write([][2]float64{{1, 2}}, 0))
			}

			got, err := g.MarshalJSON()

			require.NoError(t, err)
			assert.Equal(t, c.want, string(got))
		})
	}
}
