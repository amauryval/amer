package tiles

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

const (
	projectLambert    = `{"type":"Point","coordinates":[652469.02,6862035.26]}`
	projectCalifornia = `{"type":"Point","coordinates":[-121.5,38.5]}`
	projectOutside    = `{"type":"Point","coordinates":[2,95]}`
	projectAltitude   = `{"type":"Point","coordinates":[2.35,48.85,12]}`
	projectMixed      = `{"type":"LineString","coordinates":[[2.35,48.85,5],[2.36,48.86]]}`
)

type projectedPoint struct {
	Coordinates []float64 `json:"coordinates"`
}

type projectedLine struct {
	Coordinates [][]float64 `json:"coordinates"`
}

func setupParis(t *testing.T) string {
	t.Helper()
	lon, lat := setupLonLat(t, 652469.02, 6862035.26)
	return fmt.Sprintf(`{"type":"Point","coordinates":[%v,%v]}`, lon, lat)
}

func setupAnswer(srid, from int, geometries ...string) *schema.Projection {
	answer := &schema.Projection{SRID: srid}
	for _, geometry := range geometries {
		answer.Add(geometry, from, false)
	}
	return answer
}

func setupWritten(t *testing.T, g *schema.Projected, out any) {
	t.Helper()
	content, err := json.Marshal(g)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(content, out))
}

func decimalsOf(value float64) int {
	text := strconv.FormatFloat(value, 'f', -1, 64)
	if at := strings.IndexByte(text, '.'); at >= 0 {
		return len(text) - at - 1
	}
	return 0
}

func Test_Maker_Project(t *testing.T) {
	lon, lat := setupLonLat(t, 652469.02, 6862035.26)
	paris := setupParis(t)
	cases := []struct {
		name         string
		from, to     int
		geometry     string
		wantDecimals int
		want         []float64
		tolerance    float64
	}{
		{name: "WGS 84 to Lambert 93 has its metres at 3 decimals at most", from: 4326, to: 2154,
			geometry: paris, wantDecimals: 3, want: []float64{652469.02, 6862035.26}, tolerance: 1e-3},
		{name: "Lambert 93 to WGS 84 has its degrees at 9 decimals at most", from: 2154, to: 4326,
			geometry: projectLambert, wantDecimals: 9, want: []float64{lon, lat}, tolerance: 1e-8},
		{name: "WGS 84 to a projection in feet has 3 decimals at most", from: 4326, to: 2227,
			geometry: projectCalifornia, wantDecimals: 3},
		{name: "WGS 84 to a projection in grads has 9 decimals at most", from: 4326, to: 4807,
			geometry: paris, wantDecimals: 9},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			answer := setupAnswer(c.to, c.from, c.geometry)
			require.NoError(t, shared.Project(context.Background(), "caller", answer))
			var point projectedPoint
			setupWritten(t, answer.Geometries[0], &point)
			for _, value := range point.Coordinates {
				assert.LessOrEqual(t, decimalsOf(value), c.wantDecimals)
			}
			if c.want != nil {
				assert.InDeltaSlice(t, c.want, point.Coordinates, c.tolerance)
			}
		})
	}
}

func Test_Maker_Project_Positions(t *testing.T) {
	t.Run("an altitude is kept as it is", func(t *testing.T) {
		answer := setupAnswer(2154, 4326, projectAltitude)
		require.NoError(t, shared.Project(context.Background(), "caller", answer))
		var point projectedPoint
		setupWritten(t, answer.Geometries[0], &point)
		require.Len(t, point.Coordinates, 3)
		assert.Equal(t, 12.0, point.Coordinates[2])
	})
	t.Run("mixed altitudes are kept as they are", func(t *testing.T) {
		answer := setupAnswer(2154, 4326, projectMixed)
		require.NoError(t, shared.Project(context.Background(), "caller", answer))
		var line projectedLine
		setupWritten(t, answer.Geometries[0], &line)
		require.Len(t, line.Coordinates, 2)
		require.Len(t, line.Coordinates[0], 3)
		assert.Equal(t, 5.0, line.Coordinates[0][2])
		assert.Len(t, line.Coordinates[1], 2)
	})
	t.Run("a latitude of 95 gives a null geometry and leaves the others", func(t *testing.T) {
		answer := setupAnswer(2154, 4326, setupParis(t), projectOutside)
		require.NoError(t, shared.Project(context.Background(), "caller", answer))
		var point projectedPoint
		setupWritten(t, answer.Geometries[0], &point)
		assert.Len(t, point.Coordinates, 2)
		content, err := json.Marshal(answer.Geometries[1])
		require.NoError(t, err)
		assert.Equal(t, "null", string(content))
	})
}

func Test_Maker_Project_Errors(t *testing.T) {
	cases := []struct {
		name     string
		to, from int
		geometry string
		needed   bool
	}{
		{name: "an unknown target", to: 999999, from: 4326, geometry: projectCalifornia},
		{name: "an unknown target with no geometry, when one is needed", to: 999999, needed: true},
		{name: "an unknown source", to: 2154, from: 999999, geometry: projectCalifornia},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			answer := &schema.Projection{SRID: c.to, Needed: c.needed}
			if c.geometry != "" {
				answer.Add(c.geometry, c.from, false)
			}
			err := shared.Project(context.Background(), "caller", answer)
			var unknown *UnknownProjectionError
			require.ErrorAs(t, err, &unknown)
			assert.Equal(t, 999999, unknown.SRID)
			assert.ErrorContains(t, err, "EPSG:999999")
		})
	}
	t.Run("without the extension, unavailable", func(t *testing.T) {
		answer := setupAnswer(2154, 4326, projectCalifornia)
		err := setupNoExtensions(t).Project(context.Background(), "caller", answer)
		require.ErrorIs(t, err, ErrUnavailable)
	})
}

func Test_Maker_Project_Slots(t *testing.T) {
	m := setupMaker(t)
	ctx := setupTimed(t)
	for range slots() {
		_, err := m.slots.Take(ctx, "busy")
		require.NoError(t, err)
	}
	answer := setupAnswer(2154, 4326, projectCalifornia)
	done := make(chan error, 1)
	go func() { done <- m.Project(ctx, "caller", answer) }()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(awaitFor):
		t.Fatal("the conversion waited for the slots of the tiles")
	}
}
