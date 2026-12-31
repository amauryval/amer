package datafile

import (
	"cmp"
	"context"
	"database/sql"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	scatter = "SELECT 1 AS id, ST_Point(0.5, 0.5) AS geom, 'a' AS name " +
		"UNION ALL SELECT 2, ST_Point(1.5, 0.5), 'b' " +
		"UNION ALL SELECT 3, ST_Point(2.5, 0.5), 'c' " +
		"UNION ALL SELECT 4, ST_MakeEnvelope(10, 10, 20, 20), 'd'"
	unknownGeo = `{"version":"1.1.0","primary_column":"geom","columns":{"geom":{"encoding":"WKB",` +
		`"geometry_types":[],"crs":null}}}`
)

func setupTiled(t *testing.T, r *Reader, src Source, column string, params url.Values) Tiled {
	t.Helper()
	tiled, err := r.Tiled(t.Context(), src, column, params)
	require.NoError(t, err)
	return tiled
}

func setupObjects(t *testing.T, tiled Tiled, window schema.Window) [][]any {
	t.Helper()
	query, args := tiled.Select(window)
	var objects [][]any
	err := tiled.Lend(t.Context(), func(ctx context.Context, conn *sql.Conn) error {
		return scan(ctx, conn, 8+len(tiled.Properties), func(row []any) {
			objects = append(objects, row)
		}, query, args...)
	})
	require.NoError(t, err)
	slices.SortFunc(objects, func(a, b []any) int { return cmp.Compare(a[0].(int64), b[0].(int64)) })
	return objects
}

func setupExtent(t *testing.T, tiled Tiled) (int64, *schema.Box) {
	t.Helper()
	count, box, err := tiled.Extent(t.Context())
	require.NoError(t, err)
	return count, box
}

func numberOf(v any) float64 {
	switch n := v.(type) {
	case int32:
		return float64(n)
	case int64:
		return float64(n)
	case float64:
		return n
	}
	return math.NaN()
}

func shapeOf(objects [][]any) [][]any {
	shapes := make([][]any, len(objects))
	for i, row := range objects {
		head := []any{numberOf(row[0]), numberOf(row[1]), row[2] != nil, numberOf(row[3]), numberOf(row[4]),
			numberOf(row[5]), numberOf(row[6]), numberOf(row[7])}
		shapes[i] = append(head, row[8:]...)
	}
	return shapes
}

func ranksOf(objects [][]any) []any {
	ranks := make([]any, len(objects))
	for i, row := range objects {
		ranks[i] = row[0]
	}
	return ranks
}

func Test_Reader_Tiled_Refused(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, scatter)
	unknown := setupGeoParquetMeta(t, contents, scatter, unknownGeo)
	cases := []struct {
		name     string
		src      Source
		column   string
		wantErr  error
		wantCode string
	}{
		{name: "unknown column", src: src, column: "zz", wantErr: store.ErrNotFound},
		{name: "column not a geometry", src: src, column: "name", wantErr: store.ErrNotFound},
		{name: "projection not told", src: unknown, column: "geom", wantCode: CodeUnknownSRID},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := r.Tiled(t.Context(), c.src, c.column, nil)
			if c.wantCode != "" {
				assert.Equal(t, c.wantCode, failureOf(t, err).Code)
				return
			}
			assert.ErrorIs(t, err, c.wantErr)
		})
	}
}

func Test_Reader_Tiled_Objects(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, scatter)
	tiled := setupTiled(t, r, src, "geom", url.Values{"fields": {"name"}})
	area := &schema.Box{XMin: 0, XMax: 2, YMin: 0, YMax: 1}
	cases := []struct {
		name   string
		window schema.Window
		want   [][]any
	}{
		{name: "every object in file order", want: [][]any{
			{1.0, 1.0, true, 0.0, 0.0, 0.0, 0.0, 0.0, "a"},
			{2.0, 1.0, true, 0.0, 0.0, 0.0, 0.0, 0.0, "b"},
			{3.0, 1.0, true, 0.0, 0.0, 0.0, 0.0, 0.0, "c"},
			{4.0, 1.0, true, 0.0, 0.0, 0.0, 0.0, 0.0, "d"},
		}},
		{name: "only the rows of the area", window: schema.Window{Area: area}, want: [][]any{
			{1.0, 1.0, true, 0.0, 0.0, 0.0, 0.0, 0.0, "a"},
			{2.0, 1.0, true, 0.0, 0.0, 0.0, 0.0, 0.0, "b"},
		}},
		{name: "small objects merged by cell of two pixels", window: schema.Window{PixelX: 1, PixelY: 1},
			want: [][]any{
				{1.0, 2.0, false, 0.5, 0.5, 1.5, 0.5, 0.0, nil},
				{3.0, 1.0, false, 2.5, 0.5, 2.5, 0.5, 0.0, "c"},
				{4.0, 1.0, true, 0.0, 0.0, 0.0, 0.0, 0.0, "d"},
			}},
		{name: "merged in the area only", window: schema.Window{Area: area, PixelX: 1, PixelY: 1},
			want: [][]any{
				{1.0, 2.0, false, 0.5, 0.5, 1.5, 0.5, 0.0, nil},
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, shapeOf(setupObjects(t, tiled, c.window)))
		})
	}
}

func Test_Reader_Tiled_Filters(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, scatter)
	cases := []struct {
		name   string
		params url.Values
		want   []any
	}{
		{name: "from a rank", params: url.Values{"filter[id][gte]": {"2"}}, want: []any{int64(2), int64(3), int64(4)}},
		{name: "several values", params: url.Values{"filter[name][in]": {"a", "c"}}, want: []any{int64(1), int64(3)}},
		{name: "none", params: url.Values{"filter[id][gt]": {"9"}}, want: []any{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tiled := setupTiled(t, r, src, "geom", c.params)
			assert.Equal(t, c.want, ranksOf(setupObjects(t, tiled, schema.Window{})))
		})
	}
}

func Test_Reader_Tiled_Extent(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, scatter)
	withNull := setupGeoParquet(t, contents, scatter+" UNION ALL SELECT 5, CAST(NULL AS GEOMETRY), 'e'")
	none := setupGeoParquetMeta(t, contents, "SELECT 1 AS id, CAST(NULL AS GEOMETRY) AS geom", bboxGeo)
	whole := &schema.Box{XMin: 0.5, XMax: 20, YMin: 0.5, YMax: 20}
	cases := []struct {
		name      string
		src       Source
		params    url.Values
		wantCount int64
		wantBox   *schema.Box
	}{
		{name: "every object", src: src, wantCount: 4, wantBox: whole},
		{name: "rows without geometry are not counted", src: withNull, wantCount: 4, wantBox: whole},
		{name: "filtered", src: src, params: url.Values{"filter[id][lte]": {"2"}},
			wantCount: 2, wantBox: &schema.Box{XMin: 0.5, XMax: 1.5, YMin: 0.5, YMax: 0.5}},
		{name: "filter matching nothing", src: src, params: url.Values{"filter[id][gt]": {"9"}}},
		{name: "no geometry", src: none},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			count, box := setupExtent(t, setupTiled(t, r, c.src, "geom", c.params))
			assert.Equal(t, c.wantCount, count)
			assert.Equal(t, c.wantBox, box)
		})
	}
}

func Test_Reader_Tiled_Properties(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, "SELECT 1 AS id, ST_Point(0.5, 0.5) AS geom, repeat('é', 250) AS long_text, "+
		"'' AS empty_text, DATE '2026-02-01' AS day_of, TIMESTAMP '2026-02-01 03:04:05.123' AS moment")
	tiled := setupTiled(t, r, src, "geom", url.Values{"fields": {"long_text,empty_text,day_of,moment"}})
	assert.Equal(t, []schema.TileProperty{
		{Name: "long_text", Type: schema.Text},
		{Name: "empty_text", Type: schema.Text},
		{Name: "day_of", Type: schema.Date},
		{Name: "moment", Type: schema.Instant},
	}, tiled.Properties)
	objects := setupObjects(t, tiled, schema.Window{})
	require.Len(t, objects, 1)
	assert.Equal(t, []any{strings.Repeat("é", 200), nil, "2026-02-01", "2026-02-01T03:04:05.123Z"}, objects[0][8:])
}

func Test_Reader_Tiled_Names(t *testing.T) {
	name, property := `it's "x"`, `say "hi"`
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, "SELECT ST_Point(0.5, 0.5) AS "+quoted(name)+", 'v' AS "+quoted(property))
	tiled := setupTiled(t, r, src, name, url.Values{"fields": {property}, "filter[" + property + "]": {"v"}})
	objects := setupObjects(t, tiled, schema.Window{})
	require.Len(t, objects, 1)
	assert.Equal(t, []any{"v"}, objects[0][8:])
	count, _ := setupExtent(t, tiled)
	assert.Equal(t, int64(1), count)
	mismatch := setupTiled(t, r, src, name, url.Values{"fields": {property}, "filter[" + property + "]": {"w"}})
	assert.Empty(t, setupObjects(t, mismatch, schema.Window{}))
}

func Test_Reader_Tiled_Key(t *testing.T) {
	contents := setupContents(t)
	r := setupReader(t, contents)
	src := setupGeoParquet(t, contents, "SELECT 1 AS id, ST_Point(0.5, 0.5) AS geom, ST_Point(3, 3) AS place")
	base := setupTiled(t, r, src, "geom", url.Values{"filter[id][gte]": {"2"}})
	cases := []struct {
		name     string
		column   string
		params   url.Values
		wantSame bool
	}{
		{name: "same column and filters", column: "geom", params: url.Values{"filter[id][gte]": {"2"}}, wantSame: true},
		{name: "another column", column: "place", params: url.Values{"filter[id][gte]": {"2"}}},
		{name: "another filter", column: "geom", params: url.Values{"filter[id][gte]": {"3"}}},
		{name: "no filter", column: "geom"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			other := setupTiled(t, r, src, c.column, c.params)
			if c.wantSame {
				assert.Equal(t, base.Key, other.Key)
				return
			}
			assert.NotEqual(t, base.Key, other.Key)
		})
	}
}
