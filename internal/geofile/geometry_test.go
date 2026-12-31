package geofile

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Reader_Stream_KML_Geometries(t *testing.T) {
	cases := []struct {
		name     string
		geometry string
		want     any
	}{
		{name: "a line", geometry: lineKML,
			want: json.RawMessage(`{"type":"LineString","coordinates":[[2.35,48.85],[3.5,45.25]]}`)},
		{name: "a polygon with a hole", geometry: holedKML,
			want: json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,4],[0,0]],[[1,1],[2,1],[2,2],[1,2],[1,1]]]}`)},
		{name: "several points", geometry: `<MultiGeometry>` + pointKML + pointKMLb + `</MultiGeometry>`,
			want: json.RawMessage(`{"type":"MultiPoint","coordinates":[[2.35,48.85],[3.5,45.25]]}`)},
		{name: "one point of a multiple", geometry: `<MultiGeometry>` + pointKML + `</MultiGeometry>`,
			want: json.RawMessage(`{"type":"MultiPoint","coordinates":[[2.35,48.85]]}`)},
		{name: "several polygons", geometry: `<MultiGeometry>` + squareKML + squareKMLb + `</MultiGeometry>`,
			want: json.RawMessage(`{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,0]]],[[[5,5],[6,5],[6,6],[5,5]]]]}`)},
		{name: "several kinds", geometry: `<MultiGeometry>` + pointKML + lineKML + `</MultiGeometry>`,
			want: json.RawMessage(`{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[2.35,48.85]},` +
				`{"type":"LineString","coordinates":[[2.35,48.85],[3.5,45.25]]}]}`)},
		{name: "a height", geometry: `<Point><coordinates>2.35,48.85,120</coordinates></Point>`,
			want: json.RawMessage(`{"type":"Point","coordinates":[2.35,48.85,120]}`)},
		{name: "no geometry", geometry: "", want: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contents := setupContents(t)
			r := setupReader(t, contents)
			src := setupFile(t, contents, "roads.kml", []byte(placemarkOpen+c.geometry+placemarkClose))
			_, rows := streamOf(t, r, src, setupWanted(t, r, src))
			assert.Equal(t, [][]any{{"a", nil, c.want}}, rows)
		})
	}
}
