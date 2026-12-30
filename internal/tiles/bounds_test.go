package tiles

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Maker_Bounds(t *testing.T) {
	cases := []struct {
		name      string
		srid      int
		box       schema.Box
		want      *schema.Box
		tolerance float64
	}{
		{name: "a world box of WGS 84 clamped to the map", srid: 4326, box: schema.Box{XMin: -200, XMax: 200, YMin: -95, YMax: 95},
			want: &schema.Box{XMin: -180, XMax: 180, YMin: -85.06, YMax: 85.06}, tolerance: 1e-6},
		{name: "a degenerate box of one point", srid: 4326, box: schema.Box{XMin: 3, XMax: 3, YMin: 4, YMax: 4},
			want: &schema.Box{XMin: 3, XMax: 3, YMin: 4, YMax: 4}, tolerance: 1e-6},
		{name: "a box of Lambert 93 in degrees", srid: 2154, box: schema.Box{XMin: 100000, XMax: 1200000, YMin: 6000000, YMax: 7100000},
			want: &schema.Box{XMin: -5.495, XMax: 10.087, YMin: 40.860, YMax: 50.996}, tolerance: 0.05},
		{name: "a box with no point on the earth is nil", srid: 32631, box: schema.Box{XMin: 1e9, XMax: 1e10, YMin: 1e9, YMax: 1e10}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := shared.Bounds(context.Background(), c.srid, c.box)
			require.NoError(t, err)
			if c.want == nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.InDelta(t, c.want.XMin, got.XMin, c.tolerance)
			assert.InDelta(t, c.want.XMax, got.XMax, c.tolerance)
			assert.InDelta(t, c.want.YMin, got.YMin, c.tolerance)
			assert.InDelta(t, c.want.YMax, got.YMax, c.tolerance)
		})
	}
}

func Test_Maker_Bounds_Errors(t *testing.T) {
	box := schema.Box{XMin: 0, XMax: 1, YMin: 0, YMax: 1}
	t.Run("an unknown EPSG code", func(t *testing.T) {
		_, err := shared.Bounds(context.Background(), 999999, box)
		var unknown *UnknownProjectionError
		require.ErrorAs(t, err, &unknown)
		assert.Equal(t, 999999, unknown.SRID)
	})
	t.Run("a closed maker", func(t *testing.T) {
		m := setupMaker(t)
		require.NoError(t, m.Close())
		_, err := m.Bounds(context.Background(), 4326, box)
		require.ErrorIs(t, err, ErrUnavailable)
	})
	t.Run("the extensions unavailable", func(t *testing.T) {
		_, err := setupNoExtensions(t).Bounds(context.Background(), 4326, box)
		require.ErrorIs(t, err, ErrUnavailable)
	})
}
