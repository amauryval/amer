package tiles

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

const (
	measureEast        = `{"type":"LineString","coordinates":[[0,0],[1,0]]}`
	measureNorth       = `{"type":"LineString","coordinates":[[0,0],[0,1]]}`
	measureFar         = `{"type":"LineString","coordinates":[[2,48],[3,48]]}`
	measureOutside     = `{"type":"LineString","coordinates":[[95,95],[96,96]]}`
	measureParis       = `{"type":"Polygon","coordinates":[[[2,48],[3,48],[3,49],[2,49],[2,48]]]}`
	measureHoled       = `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,1],[0,0]],[[0.25,0.25],[0.75,0.25],[0.75,0.75],[0.25,0.75],[0.25,0.25]]]}`
	measureHoledTurned = `{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,1],[0,0]],[[0.25,0.25],[0.25,0.75],[0.75,0.75],[0.75,0.25],[0.25,0.25]]]}`
	measureTwice       = `{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,1],[0,0]]],[[[0,0],[1,0],[1,1],[0,1],[0,0]]]]}`
	measureLambert     = `{"type":"Polygon","coordinates":[[[700000,6600000],[700100,6600000],[700100,6600100],[700000,6600100],[700000,6600000]]]}`
	measurePoint       = `{"type":"Point","coordinates":[2.35,48.85,12]}`
	measureMultiPoint  = `{"type":"MultiPoint","coordinates":[[2.35,48.85]]}`
	measureEmpty       = `{"type":"GeometryCollection","geometries":[]}`
	measureMixed       = `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[0,0,5]},{"type":"LineString","coordinates":[[0,0],[1,0]]}]}`
	measureFarPoint    = `{"type":"Point","coordinates":[1e10,1e10]}`
)

func floatOf(value float64) *float64 { return &value }

func Test_Maker_Measure(t *testing.T) {
	cases := []struct {
		name      string
		srid      int
		geometry  string
		want      schema.Measures
		tolerance float64
	}{
		{name: "a line east", srid: 4326, geometry: measureEast,
			want: schema.Measures{Length: floatOf(111319.4908)}, tolerance: 1e-6},
		{name: "a line north", srid: 4326, geometry: measureNorth,
			want: schema.Measures{Length: floatOf(110574.3886)}, tolerance: 1e-6},
		{name: "a line read as longitude then latitude", srid: 4326, geometry: measureFar,
			want: schema.Measures{Length: floatOf(74624.8305)}, tolerance: 1e-6},
		{name: "a polygon has an area and a perimeter", srid: 4326, geometry: measureParis,
			want: schema.Measures{Area: floatOf(8217589924.77), Perimeter: floatOf(370196.168)}, tolerance: 1e-6},
		{name: "a square with a hole leaves the hole out of its area", srid: 4326, geometry: measureHoled,
			want: schema.Measures{Area: floatOf(9231614224.8), Perimeter: floatOf(665659.51)}, tolerance: 1e-6},
		{name: "a square with a hole turned the other way", srid: 4326, geometry: measureHoledTurned,
			want: schema.Measures{Area: floatOf(9231614224.8), Perimeter: floatOf(665659.51)}, tolerance: 1e-6},
		{name: "a multiple polygon counts each part whole", srid: 4326, geometry: measureTwice,
			want: schema.Measures{Area: floatOf(24617556722.9), Perimeter: floatOf(887541.83)}, tolerance: 1e-6},
		{name: "a square in Lambert 93", srid: 2154, geometry: measureLambert,
			want: schema.Measures{Area: floatOf(10019.0), Perimeter: floatOf(400.38)}, tolerance: 1e-3},
		{name: "a point has a position and nothing else", srid: 4326, geometry: measurePoint,
			want: schema.Measures{Position: &[2]float64{2.35, 48.85}}, tolerance: 1e-6},
		{name: "a multiple point of one point is nothing", srid: 4326, geometry: measureMultiPoint,
			tolerance: 1e-6},
		{name: "an empty collection is nothing", srid: 4326, geometry: measureEmpty, tolerance: 1e-6},
		{name: "a collection gives the length of its lines", srid: 4326, geometry: measureMixed,
			want: schema.Measures{Length: floatOf(111319.4908)}, tolerance: 1e-6},
		{name: "a line out of the globe is nothing", srid: 4326, geometry: measureOutside, tolerance: 1e-6},
		{name: "a point out of the globe in UTM is nothing", srid: 32631, geometry: measureFarPoint, tolerance: 1e-6},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := shared.Measure(context.Background(), c.srid, c.geometry)
			require.NoError(t, err)
			assertMeasures(t, c.want, got, c.tolerance)
		})
	}
}

func Test_Maker_Measure_Errors(t *testing.T) {
	t.Run("an unknown EPSG code", func(t *testing.T) {
		_, err := shared.Measure(context.Background(), 999999, measureFar)
		var unknown *UnknownProjectionError
		require.ErrorAs(t, err, &unknown)
		assert.Equal(t, 999999, unknown.SRID)
	})
	t.Run("a closed maker", func(t *testing.T) {
		m := setupMaker(t)
		require.NoError(t, m.Close())
		_, err := m.Measure(context.Background(), 4326, measureFar)
		require.ErrorIs(t, err, ErrUnavailable)
	})
	t.Run("the extensions unavailable", func(t *testing.T) {
		_, err := setupNoExtensions(t).Measure(context.Background(), 4326, measureFar)
		require.ErrorIs(t, err, ErrUnavailable)
	})
}

func assertMeasures(t *testing.T, want, got schema.Measures, tolerance float64) {
	t.Helper()
	assertMeasure(t, want.Length, got.Length, tolerance)
	assertMeasure(t, want.Area, got.Area, tolerance)
	assertMeasure(t, want.Perimeter, got.Perimeter, tolerance)
	if want.Position == nil {
		assert.Nil(t, got.Position)
		return
	}
	require.NotNil(t, got.Position)
	assert.InEpsilon(t, want.Position[0], got.Position[0], tolerance)
	assert.InEpsilon(t, want.Position[1], got.Position[1], tolerance)
}

func assertMeasure(t *testing.T, want, got *float64, tolerance float64) {
	t.Helper()
	if want == nil {
		assert.Nil(t, got)
		return
	}
	require.NotNil(t, got)
	assert.InEpsilon(t, *want, *got, tolerance)
}
