package schema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupGeometryField(shape Shape, required bool) *Field {
	return &Field{Name: "a", Type: Geometry, Shape: shape, SRID: 4326, Required: required}
}

func Test_Field_CheckGeometry(t *testing.T) {
	cases := []struct {
		name  string
		shape Shape
		given string
		want  string
	}{
		{name: "a point", shape: PointShape, given: `{"type":"Point","coordinates":[1,2]}`,
			want: `{"type":"Point","coordinates":[1,2]}`},
		{name: "several points", shape: PointShape, given: `{"type":"MultiPoint","coordinates":[[1,2]]}`,
			want: `{"type":"MultiPoint","coordinates":[[1,2]]}`},
		{name: "a line", shape: LineStringShape, given: `{"type":"LineString","coordinates":[[1,2],[3,4]]}`,
			want: `{"type":"LineString","coordinates":[[1,2],[3,4]]}`},
		{name: "several lines", shape: LineStringShape, given: `{"type":"MultiLineString","coordinates":[[[1,2],[3,4]]]}`,
			want: `{"type":"MultiLineString","coordinates":[[[1,2],[3,4]]]}`},
		{name: "a polygon", shape: PolygonShape, given: `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`,
			want: `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`},
		{name: "several polygons", shape: PolygonShape,
			given: `{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,0]]]]}`,
			want:  `{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,0]]]]}`},
		{name: "a polygon with a hole", shape: PolygonShape,
			given: `{"type":"Polygon","coordinates":[[[0,0],[9,0],[9,9],[0,0]],[[5,1],[6,1],[6,2],[5,1]]]}`,
			want:  `{"type":"Polygon","coordinates":[[[0,0],[9,0],[9,9],[0,0]],[[5,1],[6,1],[6,2],[5,1]]]}`},
		{name: "a polygon crossing itself", shape: PolygonShape,
			given: `{"type":"Polygon","coordinates":[[[0,0],[1,1],[1,0],[0,1],[0,0]]]}`,
			want:  `{"type":"Polygon","coordinates":[[[0,0],[1,1],[1,0],[0,1],[0,0]]]}`},
		{name: "a ring closed by the same number written otherwise", shape: PolygonShape,
			given: `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0.0,0]]]}`,
			want:  `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0.0,0]]]}`},
		{name: "numbers no float holds", shape: PointShape,
			given: `{"type":"Point","coordinates":[2.350,48.85000000000000001]}`,
			want:  `{"type":"Point","coordinates":[2.350,48.85000000000000001]}`},
		{name: "an integer no float holds", shape: PointShape,
			given: `{"type":"Point","coordinates":[12345678901234567890,1]}`,
			want:  `{"type":"Point","coordinates":[12345678901234567890,1]}`},
		{name: "an altitude, its literal kept", shape: PointShape, given: `{"type":"Point","coordinates":[1,2,35.50]}`,
			want: `{"type":"Point","coordinates":[1,2,35.50]}`},
		{name: "positions with and without an altitude", shape: LineStringShape,
			given: `{"type":"LineString","coordinates":[[1,2],[3,4,5]]}`,
			want:  `{"type":"LineString","coordinates":[[1,2],[3,4,5]]}`},
		{name: "a ring closed with its altitude", shape: PolygonShape,
			given: `{"type":"Polygon","coordinates":[[[0,0,1],[1,0,1],[1,1,1],[0,0,1]]]}`,
			want:  `{"type":"Polygon","coordinates":[[[0,0,1],[1,0,1],[1,1,1],[0,0,1]]]}`},
		{name: "a ring turning clockwise", shape: PolygonShape,
			given: `{"type":"Polygon","coordinates":[[[0,0],[0,1],[1,1],[0,0]]]}`,
			want:  `{"type":"Polygon","coordinates":[[[0,0],[0,1],[1,1],[0,0]]]}`},
		{name: "a mixed collection, the types first", shape: CollectionShape,
			given: `{"geometries":[{"coordinates":[1.0,2],"type":"Point"},` +
				`{"type":"MultiLineString","coordinates":[[[1,2],[3,4]]]}],"type":"GeometryCollection"}`,
			want: `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1.0,2]},` +
				`{"type":"MultiLineString","coordinates":[[[1,2],[3,4]]]}]}`},
		{name: "an empty collection", shape: CollectionShape, given: `{"type":"GeometryCollection","geometries":[]}`,
			want: `{"type":"GeometryCollection","geometries":[]}`},
		{name: "spaces and the type given last", shape: PointShape,
			given: `{ "coordinates": [1, 2], "type": "Point" }`,
			want:  `{"type":"Point","coordinates":[1,2]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := setupGeometryField(c.shape, false)

			stored, problem := field.Check(json.RawMessage(c.given))

			require.Nil(t, problem)
			assert.Equal(t, c.want, stored)
			assert.Equal(t, json.RawMessage(c.want), field.Serve(stored))
		})
	}
}

func Test_Field_CheckGeometry_Refused(t *testing.T) {
	noGeometry := map[string]any{"type": "geometry"}
	cases := []struct {
		name       string
		shape      Shape
		required   bool
		given      any
		wantCode   string
		wantParams map[string]any
	}{
		{name: "a missing value", shape: PointShape},
		{name: "a null", shape: PointShape, given: json.RawMessage(`null`)},
		{name: "a missing value of a required field", shape: PointShape, required: true, wantCode: CodeRequired},
		{name: "a null of a required field", shape: PointShape, required: true, given: json.RawMessage(`null`),
			wantCode: CodeRequired},
		{name: "a collection on a point field", shape: PointShape,
			given:    json.RawMessage(`{"type":"GeometryCollection","geometries":[]}`),
			wantCode: CodeShape, wantParams: map[string]any{"shape": "point"}},
		{name: "a point on a collection field", shape: CollectionShape,
			given:    json.RawMessage(`{"type":"Point","coordinates":[1,2]}`),
			wantCode: CodeShape, wantParams: map[string]any{"shape": "geometrycollection"}},
		{name: "a collection in a collection", shape: CollectionShape,
			given: json.RawMessage(`{"type":"GeometryCollection","geometries":[` +
				`{"type":"GeometryCollection","geometries":[]}]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a collection whose geometries are no list", shape: CollectionShape,
			given:    json.RawMessage(`{"type":"GeometryCollection","geometries":null}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a collection with coordinates", shape: CollectionShape,
			given:    json.RawMessage(`{"type":"GeometryCollection","geometries":[],"coordinates":null}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a collection holding a wrong geometry", shape: CollectionShape,
			given:    json.RawMessage(`{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1]}]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a feature", shape: PointShape,
			given:    json.RawMessage(`{"type":"Feature","geometry":{"type":"Point","coordinates":[1,2]}}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "an unknown type", shape: PointShape, given: json.RawMessage(`{"type":"Circle","coordinates":[1,2]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "no type", shape: PointShape, given: json.RawMessage(`{"coordinates":[1,2]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "no coordinates", shape: PointShape, given: json.RawMessage(`{"type":"Point"}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "another key", shape: PointShape,
			given:    json.RawMessage(`{"type":"Point","coordinates":[1,2],"bbox":[1,2,1,2]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a position of one number", shape: PointShape, given: json.RawMessage(`{"type":"Point","coordinates":[1]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a position of four numbers", shape: PointShape, given: json.RawMessage(`{"type":"Point","coordinates":[1,2,3,4]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a coordinate that is a text", shape: PointShape,
			given:    json.RawMessage(`{"type":"Point","coordinates":["1",2]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a coordinate that is not finite", shape: PointShape,
			given:    json.RawMessage(`{"type":"Point","coordinates":[1e400,2]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a line of one position", shape: LineStringShape,
			given:    json.RawMessage(`{"type":"LineString","coordinates":[[1,2]]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a ring of three positions", shape: PolygonShape,
			given:    json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[0,0]]]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a ring not closed", shape: PolygonShape,
			given:    json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,1]]]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a ring closed at another altitude", shape: PolygonShape,
			given:    json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0,1],[1,0,1],[1,1,1],[0,0,2]]]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a ring closed without its altitude", shape: PolygonShape,
			given:    json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0,1],[1,0,1],[1,1,1],[0,0]]]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a polygon without a ring", shape: PolygonShape, given: json.RawMessage(`{"type":"Polygon","coordinates":[]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a multiple form without a part", shape: PointShape,
			given:    json.RawMessage(`{"type":"MultiPoint","coordinates":[]}`),
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a text holding a geometry", shape: PointShape, given: `{"type":"Point","coordinates":[1,2]}`,
			wantCode: CodeType, wantParams: noGeometry},
		{name: "a line on a point field", shape: PointShape,
			given:    json.RawMessage(`{"type":"LineString","coordinates":[[1,2],[3,4]]}`),
			wantCode: CodeShape, wantParams: map[string]any{"shape": "point"}},
		{name: "a point on a polygon field", shape: PolygonShape,
			given:    json.RawMessage(`{"type":"Point","coordinates":[1,2]}`),
			wantCode: CodeShape, wantParams: map[string]any{"shape": "polygon"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stored, problem := setupGeometryField(c.shape, c.required).Check(c.given)

			if c.wantCode == "" {
				assert.Nil(t, problem)
				assert.Nil(t, stored)
				return
			}
			require.NotNil(t, problem)
			assert.Equal(t, c.wantCode, problem.Code)
			assert.Equal(t, c.wantParams, problem.Params)
		})
	}
}

func Test_Field_CanGeometry(t *testing.T) {
	cases := []struct {
		name    string
		ability Ability
		want    bool
	}{
		{name: "asked whether it is empty", ability: TakesNull, want: true},
		{name: "compared", ability: TakesEquality},
		{name: "ordered", ability: TakesOrder},
		{name: "asked what it holds", ability: TakesHas},
		{name: "asked a part of it", ability: TakesPart},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, setupGeometryField(PointShape, false).Can(c.ability))
		})
	}
}

func Test_GeometryOf(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		shape Shape
		want  string
	}{
		{name: "a geometry of the shape, made compact", text: `{ "coordinates": [1.0, 2], "type": "Point" }`,
			shape: PointShape, want: `{"type":"Point","coordinates":[1.0,2]}`},
		{name: "a geometry of another shape", text: `{"type":"Point","coordinates":[1,2]}`, shape: LineStringShape},
		{name: "a structured value that is no geometry", text: `{"a":1}`, shape: PointShape},
		{name: "a null", text: `null`, shape: PointShape},
		{name: "a text that is no JSON", text: `x`, shape: PointShape},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stored, ok := GeometryOf(c.text, c.shape)

			assert.Equal(t, c.want != "", ok)
			if ok {
				assert.Equal(t, c.want, stored)
			}
		})
	}
}
