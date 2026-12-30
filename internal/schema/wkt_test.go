package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_WKT(t *testing.T) {
	cases := []struct {
		name   string
		stored any
		want   any
	}{
		{name: "a point", stored: `{"type":"Point","coordinates":[2.35,48.85]}`, want: "POINT (2.35 48.85)"},
		{name: "several points", stored: `{"type":"MultiPoint","coordinates":[[1,2],[3,4]]}`, want: "MULTIPOINT ((1 2), (3 4))"},
		{name: "a line", stored: `{"type":"LineString","coordinates":[[1,2],[3,4]]}`, want: "LINESTRING (1 2, 3 4)"},
		{name: "several lines", stored: `{"type":"MultiLineString","coordinates":[[[1,2],[3,4]],[[5,6],[7,8]]]}`,
			want: "MULTILINESTRING ((1 2, 3 4), (5 6, 7 8))"},
		{name: "a polygon", stored: `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`,
			want: "POLYGON ((0 0, 1 0, 1 1, 0 0))"},
		{name: "a polygon with a hole", stored: `{"type":"Polygon","coordinates":[[[0,0],[9,0],[9,9],[0,0]],[[5,1],[6,1],[6,2],[5,1]]]}`,
			want: "POLYGON ((0 0, 9 0, 9 9, 0 0), (5 1, 6 1, 6 2, 5 1))"},
		{name: "several polygons", stored: `{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,0]]],[[[5,5],[6,5],[6,6],[5,5]]]]}`,
			want: "MULTIPOLYGON (((0 0, 1 0, 1 1, 0 0)), ((5 5, 6 5, 6 6, 5 5)))"},
		{name: "a collection", stored: `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,2]},` +
			`{"type":"LineString","coordinates":[[1,2],[3,4]]}]}`, want: "GEOMETRYCOLLECTION (POINT (1 2), LINESTRING (1 2, 3 4))"},
		{name: "an empty collection", stored: `{"type":"GeometryCollection","geometries":[]}`, want: "GEOMETRYCOLLECTION EMPTY"},
		{name: "a point with an altitude", stored: `{"type":"Point","coordinates":[2.35,48.85,35]}`, want: "POINT Z (2.35 48.85 35)"},
		{name: "numbers as received", stored: `{"type":"Point","coordinates":[2.350,48.85]}`, want: "POINT (2.350 48.85)"},
		{name: "an altitude as received", stored: `{"type":"Point","coordinates":[1,2,35.50]}`, want: "POINT Z (1 2 35.50)"},
		{name: "a polygon with altitudes", stored: `{"type":"Polygon","coordinates":[[[0,0,1],[1,0,1],[1,1,1],[0,0,1]]]}`,
			want: "POLYGON Z ((0 0 1, 1 0 1, 1 1 1, 0 0 1))"},
		{name: "a collection with altitudes", stored: `{"type":"GeometryCollection","geometries":[` +
			`{"type":"Point","coordinates":[1,2,3]},{"type":"LineString","coordinates":[[1,2,3],[4,5,6]]}]}`,
			want: "GEOMETRYCOLLECTION Z (POINT Z (1 2 3), LINESTRING Z (1 2 3, 4 5 6))"},
		{name: "altitudes of some positions only", stored: `{"type":"LineString","coordinates":[[1,2],[3,4,5]]}`,
			want: "LINESTRING (1 2, 3 4)"},
		{name: "altitudes of some parts only", stored: `{"type":"GeometryCollection","geometries":[` +
			`{"type":"Point","coordinates":[1,2,3]},{"type":"LineString","coordinates":[[1,2],[3,4]]}]}`,
			want: "GEOMETRYCOLLECTION (POINT (1 2), LINESTRING (1 2, 3 4))"},
		{name: "nil stays nil", stored: nil, want: nil},
		{name: "what is no geometry is returned as it is", stored: "x", want: "x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, WKT(c.stored))
		})
	}
}
