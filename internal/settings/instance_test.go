package settings

import (
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func Test_Values_WithSpecializedLimitsAndRetention(t *testing.T) {
	cases := []struct {
		name      string
		low, high int64
		field     func(*Values) *int
	}{
		{name: "tile_rate", low: 1200, high: 6000, field: func(v *Values) *int { return &v.TileRate }},
		{name: "export_rate", low: 1, high: 60, field: func(v *Values) *int { return &v.ExportRate }},
		{name: "export_concurrent", low: 1, high: 10, field: func(v *Values) *int { return &v.ExportConcurrent }},
		{name: "socket_concurrent", low: 100, high: 500, field: func(v *Values) *int { return &v.SocketConcurrent }},
		{name: "archive_keep_days", low: 1, high: 30, field: func(v *Values) *int { return &v.ArchiveKeepDays }},
		{name: "archive_keep_weeks", low: 1, high: 52, field: func(v *Values) *int { return &v.ArchiveKeepWeeks }},
		{name: "archive_keep_others", low: 1, high: 30, field: func(v *Values) *int { return &v.ArchiveKeepOthers }},
		{name: "unheld_days", low: 1, high: 30, field: func(v *Values) *int { return &v.UnheldDays }},
		{name: "job_history", low: 20, high: 100, field: func(v *Values) *int { return &v.JobHistory }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			base := Default()
			for _, limit := range []int64{c.low, c.high} {
				want := base
				*c.field(&want) = int(limit)
				updated, err := base.With(map[string]any{c.name: json.Number(strconv.FormatInt(limit, 10))})
				require.NoError(t, err)
				assert.Equal(t, want, updated)
			}

			refusals := []struct {
				given any
				want  schema.Problem
			}{
				{given: json.Number(strconv.FormatInt(c.low-1, 10)), want: problem(c.name, schema.CodeMin, map[string]any{"min": c.low})},
				{given: json.Number(strconv.FormatInt(c.high+1, 10)), want: problem(c.name, schema.CodeMax, map[string]any{"max": c.high})},
				{given: json.Number("1.5"), want: problem(c.name, schema.CodeType, map[string]any{"type": "integer"})},
				{given: strconv.FormatInt(c.low, 10), want: problem(c.name, schema.CodeType, map[string]any{"type": "integer"})},
			}
			for _, refusal := range refusals {
				_, err := base.With(map[string]any{c.name: refusal.given})
				var invalid *store.InvalidError
				require.ErrorAs(t, err, &invalid)
				assert.Equal(t, []schema.Problem{refusal.want}, invalid.Problems)
			}
		})
	}
}

func Test_Values_WithMapView(t *testing.T) {
	cases := []struct {
		name     string
		given    any
		want     string
		wantCode string
	}{
		{name: "reset to the world view", given: ""},
		{name: "decimal coordinates in order", given: "12.5/48.1/-1.25", want: "12.5/48.1/-1.25"},
		{name: "lower zoom and coordinate boundaries", given: "0/-90/-180", want: "0/-90/-180"},
		{name: "upper boundaries", given: "22/90/180", want: "22/90/180"},
		{name: "zoom below zero", given: "-1/0/0", wantCode: schema.CodePattern},
		{name: "zoom above the maximum", given: "22.01/0/0", wantCode: schema.CodePattern},
		{name: "latitude out of range", given: "1/90.01/0", wantCode: schema.CodePattern},
		{name: "longitude out of range", given: "1/0/-180.01", wantCode: schema.CodePattern},
		{name: "missing longitude", given: "5/0", wantCode: schema.CodePattern},
		{name: "non-decimal number", given: "1e1/0/0", wantCode: schema.CodePattern},
		{name: "nonfinite coordinate", given: "1/NaN/0", wantCode: schema.CodePattern},
		{name: "string too long", given: "1/0/" + strings.Repeat("0", 81), wantCode: schema.CodePattern},
		{name: "object instead of a string", given: map[string]any{"zoom": 1}, wantCode: schema.CodeType},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			const key = "map_view"
			base := Default()
			base.MapView = "3/20/10"

			got, err := base.With(map[string]any{key: c.given})

			if c.wantCode != "" {
				var invalid *store.InvalidError
				require.ErrorAs(t, err, &invalid)
				require.Len(t, invalid.Problems, 1)
				assert.Equal(t, key, invalid.Problems[0].Path)
				assert.Equal(t, c.wantCode, invalid.Problems[0].Code)
				return
			}
			require.NoError(t, err)
			base.MapView = c.want
			assert.Equal(t, base, got)
		})
	}
}

func Test_Keeper_ChangeInstanceSettingsPersistence(t *testing.T) {
	ctx := t.Context()
	options := store.Options{Dir: t.TempDir(), Logger: slog.New(slog.DiscardHandler)}
	withOpenStore := func(run func(*store.Store, *Keeper)) {
		t.Helper()
		db, err := store.Open(ctx, options)
		require.NoError(t, err)
		defer func() { assert.NoError(t, db.Close()) }()
		run(db, setupKeeper(t, db))
	}

	saved := Default()
	saved.ExportRate, saved.ArchiveKeepOthers, saved.MapView = 25, 3, "6/46/2"
	withOpenStore(func(db *store.Store, keeper *Keeper) {
		got, err := keeper.Change(ctx, map[string]any{
			"export_rate": json.Number("25"), "archive_keep_others": json.Number("3"), "map_view": "6/46/2",
		})
		require.NoError(t, err)
		assert.Equal(t, saved, got)

		_, err = keeper.Change(ctx, map[string]any{"export_rate": json.Number("50"), "job_history": json.Number("19")})
		var invalid *store.InvalidError
		require.ErrorAs(t, err, &invalid)
		assert.Equal(t, saved, keeper.Current())
		kept, err := db.ReadSettings(ctx)
		require.NoError(t, err)
		assert.Equal(t, map[string]string{"export_rate": "25", "archive_keep_others": "3", "map_view": `"6/46/2"`}, kept)
	})
	withOpenStore(func(db *store.Store, keeper *Keeper) {
		assert.Equal(t, saved, keeper.Current())
		got, err := keeper.Change(ctx, map[string]any{
			"export_rate": json.Number("10"), "archive_keep_others": json.Number("5"), "map_view": "",
		})
		require.NoError(t, err)
		assert.Equal(t, Default(), got)
		kept, err := db.ReadSettings(ctx)
		require.NoError(t, err)
		assert.Empty(t, kept)
	})
	withOpenStore(func(_ *store.Store, keeper *Keeper) { assert.Equal(t, Default(), keeper.Current()) })
}
