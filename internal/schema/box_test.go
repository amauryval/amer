package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_BoxOf(t *testing.T) {
	cases := []struct {
		name   string
		text   string
		want   Box
		wantOK bool
	}{
		{name: "a point", text: `{"type":"Point","coordinates":[1,2]}`, want: Box{1, 1, 2, 2}, wantOK: true},
		{name: "several points", text: `{"type":"MultiPoint","coordinates":[[1,2],[3,4]]}`, want: Box{1, 3, 2, 4}, wantOK: true},
		{name: "a line", text: `{"type":"LineString","coordinates":[[1,2],[3,4]]}`, want: Box{1, 3, 2, 4}, wantOK: true},
		{name: "several lines", text: `{"type":"MultiLineString","coordinates":[[[0,0],[1,5]],[[-2,1],[3,4]]]}`,
			want: Box{-2, 3, 0, 5}, wantOK: true},
		{name: "a polygon", text: `{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,0]]]}`, want: Box{0, 4, 0, 4}, wantOK: true},
		{name: "a polygon with a hole", text: `{"type":"Polygon","coordinates":[[[0,0],[9,0],[9,9],[0,0]],[[5,1],[6,1],[6,2],[5,1]]]}`,
			want: Box{0, 9, 0, 9}, wantOK: true},
		{name: "several polygons", text: `{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,0]]],[[[5,5],[6,5],[6,6],[5,5]]]]}`,
			want: Box{0, 6, 0, 6}, wantOK: true},
		{name: "a collection holds all its parts", text: `{"type":"GeometryCollection","geometries":[` +
			`{"type":"Point","coordinates":[-1,7]},{"type":"LineString","coordinates":[[2,2],[3,3]]}]}`,
			want: Box{-1, 3, 2, 7}, wantOK: true},
		{name: "an altitude left out", text: `{"type":"Point","coordinates":[1,2,35]}`, want: Box{1, 1, 2, 2}, wantOK: true},
		{name: "altitudes of a polygon left out", text: `{"type":"Polygon","coordinates":[[[0,0,9],[4,0,9],[4,4,9],[0,0,9]]]}`,
			want: Box{0, 4, 0, 4}, wantOK: true},
		{name: "an empty collection", text: `{"type":"GeometryCollection","geometries":[]}`},
		{name: "a text that is no geometry", text: `x`},
		{name: "an empty text", text: ``},
		{name: "a structured value that is no geometry", text: `{"a":1}`},
		{name: "a null", text: `null`},
		{name: "a feature", text: `{"type":"Feature","geometry":{"type":"Point","coordinates":[1,2]}}`},
		{name: "a position of one number", text: `{"type":"Point","coordinates":[1]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			box, ok := BoxOf(c.text)

			assert.Equal(t, c.wantOK, ok)
			if c.wantOK {
				assert.Equal(t, c.want, box)
			}
		})
	}
}
