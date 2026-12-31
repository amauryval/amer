package tiles

import (
	"context"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

const (
	geometrySmallSquare = `{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}`
	geometryThinStrip   = `{"type":"Polygon","coordinates":[[[0,0],[1000000,0],[1000000,1],[0,1],[0,0]]]}`
	geometryCollection  = `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1000000,1000000]},` +
		`{"type":"Polygon","coordinates":[[[0,0],[1000000,0],[1000000,1],[0,1],[0,0]]]}]}`
	geometryLargeSquare = `{"type":"Polygon","coordinates":[[[-1000000,-1000000],[1000000,-1000000],[1000000,1000000],` +
		`[-1000000,1000000],[-1000000,-1000000]]]}`
	geometryTriangle = `{"type":"Polygon","coordinates":[[[-1000000,-1000000],[1000000,-1000000],[0,1000000],` +
		`[-1000000,-1000000]]]}`
	geometryFarTriangle = `{"type":"Polygon","coordinates":[[[1000000,-10000000],[-10000000,1000000],` +
		`[-10000000,-10000000],[1000000,-10000000]]]}`
	geometryMixedLines = `{"type":"MultiLineString","coordinates":[[[-1000000,-1000000,5],[1000000,-1000000,5]],` +
		`[[-1000000,1000000],[1000000,1000000]]]}`
)

func setupRender(t *testing.T, srid int, tile Tile, objects ...schema.TileObject) []decodedLayer {
	t.Helper()
	layer := setupLayer(srid, setupFake(objects).source)
	return decodeTile(setupMake(t, shared, layer, tile))
}

func setupOnly(t *testing.T, layers []decodedLayer) decodedFeature {
	t.Helper()
	require.Len(t, layers, 1)
	require.Len(t, layers[0].features, 1)
	return layers[0].features[0]
}

func setupLonLat(t *testing.T, x, y float64) (float64, float64) {
	t.Helper()
	db, err := shared.engine.open(context.Background(), context.Background())
	require.NoError(t, err)
	var lon, lat float64
	require.NoError(t, db.QueryRow(`SELECT ST_X(p), ST_Y(p) FROM `+
		`(SELECT ST_Transform(ST_Point(?, ?), 'EPSG:2154', 'EPSG:4326', always_xy := true) AS p)`, x, y).
		Scan(&lon, &lat))
	return lon, lat
}

func mercator(lon, lat float64) (float64, float64) {
	return lon * origin / 180, math.Log(math.Tan(math.Pi/4+lat*math.Pi/360)) * origin / math.Pi
}

func setupTileOf(zoom int, lon, lat float64) Tile {
	side := float64(int(1) << zoom)
	x, y := mercator(lon, lat)
	return Tile{Z: zoom, X: int((x + origin) / (2 * origin) * side), Y: int((origin - y) / (2 * origin) * side)}
}

func tileUnits(tile Tile, x, y float64) [2]float64 {
	bounds, span := tile.bounds(), tile.span()
	return [2]float64{(x - bounds.xmin) / span * extent, (bounds.ymax - y) / span * extent}
}

func assertAt(t *testing.T, want [2]float64, feature decodedFeature) {
	t.Helper()
	at := feature.paths[0][0]
	assert.InDelta(t, want[0], float64(at[0]), 2)
	assert.InDelta(t, want[1], float64(at[1]), 2)
}

func assertVertices(t *testing.T, want [][2]float64, feature decodedFeature) {
	t.Helper()
	require.Len(t, feature.paths, 1)
	for _, w := range want {
		assert.True(t, slices.ContainsFunc(feature.paths[0], func(g [2]int) bool {
			return math.Abs(float64(g[0])-w[0]) <= grid/2+1 && math.Abs(float64(g[1])-w[1]) <= grid/2+1
		}), "vertex %v is not in the polygon", w)
	}
}

func Test_Render_Layer(t *testing.T) {
	t.Run("a single object has the id of its record and nothing else", func(t *testing.T) {
		layers := setupRender(t, 3857, Tile{}, setupPoint("a", 0, 0))
		require.Len(t, layers, 1)
		assert.Equal(t, "a", layers[0].name)
		assert.Equal(t, uint64(4096), layers[0].extent)
		assert.Equal(t, map[string]any{"id": "a"}, setupOnly(t, layers).props)
	})
	t.Run("a merged object has its count", func(t *testing.T) {
		feature := setupOnly(t, setupRender(t, 3857, Tile{}, setupPoint("a", 1000, 1000), setupPoint("b", 2000, 2000)))
		assert.ElementsMatch(t, []string{"id", "count"}, mapKeys(feature.props))
		assert.Equal(t, int64(2), feature.props["count"])
		assert.Contains(t, []any{"a", "b"}, feature.props["id"])
	})
}

func mapKeys(props map[string]any) []string {
	var keys []string
	for key := range props {
		keys = append(keys, key)
	}
	return keys
}

func Test_Render_Merge(t *testing.T) {
	t.Run("the counts of a tile add up to its objects", func(t *testing.T) {
		layers := setupRender(t, 3857, Tile{},
			setupPoint("a", 1000, 1000), setupPoint("b", 2000, 2000), setupPoint("c", 3000, 3000),
			setupPoint("d", -1e6, 1e6), setupPoint("e", -999000, 1001000),
			setupShape("f", geometryLargeSquare))
		require.Len(t, layers, 1)
		var total int64
		for _, feature := range layers[0].features {
			total += feature.weight()
		}
		assert.Equal(t, int64(6), total)
		assert.Len(t, layers[0].features, 3)
	})
}

func Test_Render_Thinning(t *testing.T) {
	cases := []struct {
		name      string
		tile      Tile
		objects   []schema.TileObject
		wantKinds []uint64
		wantIDs   []string
	}{
		{name: "a polygon smaller than a pixel stays a polygon", objects: []schema.TileObject{setupShape("a", geometrySmallSquare)},
			wantKinds: []uint64{3}, wantIDs: []string{"a"}},
		{name: "a polygon too thin to be drawn stays a polygon", objects: []schema.TileObject{setupShape("a", geometryThinStrip)},
			wantKinds: []uint64{3}, wantIDs: []string{"a"}},
		{name: "a short line survives beside a distant point", objects: []schema.TileObject{setupShape("a",
			`{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1000000,1000000]},`+
				`{"type":"LineString","coordinates":[[0,0],[10,10]]}]}`)},
			wantKinds: []uint64{1, 2}, wantIDs: []string{"a", "a"}},
		{name: "a collection is given as its parts", objects: []schema.TileObject{setupShape("a", geometryCollection)},
			wantKinds: []uint64{1, 3}, wantIDs: []string{"a", "a"}},
		{name: "zoomed in, each object is alone", tile: Tile{Z: 18, X: 1 << 17, Y: 1 << 17},
			objects:   []schema.TileObject{setupPoint("a", 10, -10), setupPoint("b", 20, -20)},
			wantKinds: []uint64{1, 1}, wantIDs: []string{"a", "b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			layers := setupRender(t, 3857, c.tile, c.objects...)
			require.Len(t, layers, 1)
			var kinds []uint64
			for _, feature := range layers[0].features {
				kinds = append(kinds, feature.kind)
			}
			assert.ElementsMatch(t, c.wantKinds, kinds)
			assert.ElementsMatch(t, c.wantIDs, decodeIDs(layers))
		})
	}
}

func Test_Render_Merged(t *testing.T) {
	cases := []struct {
		shape    schema.Shape
		wantKind uint64
	}{
		{shape: schema.PointShape, wantKind: 1},
		{shape: schema.LineStringShape, wantKind: 2},
		{shape: schema.PolygonShape, wantKind: 3},
	}
	for _, c := range cases {
		t.Run("merged objects stay of kind "+string(c.shape), func(t *testing.T) {
			layer := setupLayer(3857, setupFake([]schema.TileObject{
				{ID: "a", Count: 3, Box: schema.Box{XMin: 100, XMax: 200, YMin: 100, YMax: 200}}}).source)
			layer.Shape = c.shape
			feature := setupOnly(t, decodeTile(setupMake(t, shared, layer, Tile{})))
			assert.Equal(t, c.wantKind, feature.kind)
			assert.Equal(t, map[string]any{"id": "a", "count": int64(3)}, feature.props)
		})
	}
}

// Two neighbours write their border with other vertices beside it: those they share stay the same.
func Test_Render_Neighbours(t *testing.T) {
	const border = `[1234.5,-900000],[60321.7,-300000],[-45678.9,300000],[2345.6,900000]`
	const back = `[2345.6,900000],[-45678.9,300000],[60321.7,-300000],[1234.5,-900000]`
	layers := setupRender(t, 3857, Tile{Z: 4, X: 7, Y: 7},
		setupShape("west", `{"type":"Polygon","coordinates":[[[-900000,0],`+border+`,[-900000,0]]]}`),
		setupShape("east", `{"type":"Polygon","coordinates":[[[900000,0],`+back+`,[900000,0]]]}`))
	require.Len(t, layers, 1)
	require.Len(t, layers[0].features, 2)
	shared := 0
	for _, at := range layers[0].features[0].paths[0] {
		if slices.Contains(layers[0].features[1].paths[0], at) {
			shared++
		}
	}
	assert.GreaterOrEqual(t, shared, 2)
}

// More than one batch of the geometries is read: none is lost.
func Test_Render_Batches(t *testing.T) {
	heavy := strings.Replace(geometryLargeSquare, `"type"`, strings.Repeat(" ", batchBytes/2)+`"type"`, 1)
	layers := setupRender(t, 3857, Tile{}, setupShape("a", heavy), setupShape("b", heavy), setupShape("c", heavy),
		setupPoint("d", 5e6, 5e6))
	assert.ElementsMatch(t, []string{"a", "b", "c", "d"}, decodeIDs(layers))
}

func Test_Render_Shape(t *testing.T) {
	t.Run("a large polygon keeps its shape", func(t *testing.T) {
		feature := setupOnly(t, setupRender(t, 3857, Tile{}, setupShape("a", geometryTriangle)))
		assert.Equal(t, uint64(3), feature.kind)
		assertVertices(t, [][2]float64{
			tileUnits(Tile{}, -1e6, -1e6), tileUnits(Tile{}, 1e6, -1e6), tileUnits(Tile{}, 0, 1e6),
		}, feature)
	})
	t.Run("a triangle whose box alone touches the tile is absent", func(t *testing.T) {
		layers := setupRender(t, 3857, Tile{Z: 1, X: 1, Y: 0},
			setupShape("tri", geometryFarTriangle), setupPoint("ok", 1e6, 1e6))
		assert.Equal(t, []string{"ok"}, decodeIDs(layers))
	})
	t.Run("a MultiLineString with altitudes on one line only has its other line in place", func(t *testing.T) {
		feature := setupOnly(t, setupRender(t, 3857, Tile{}, setupShape("a", geometryMixedLines)))
		require.Len(t, feature.paths, 2)
		feature.paths = feature.paths[1:]
		assertVertices(t, [][2]float64{
			tileUnits(Tile{}, -1e6, 1e6), tileUnits(Tile{}, 1e6, 1e6),
		}, feature)
	})
}

func Test_Render_Projection(t *testing.T) {
	t.Run("a Lambert 93 point falls where its WGS 84 point does", func(t *testing.T) {
		lon, lat := setupLonLat(t, 652469.02, 6862035.26)
		tile := setupTileOf(14, lon, lat)
		x, y := mercator(lon, lat)
		want := tileUnits(tile, x, y)
		assertAt(t, want, setupOnly(t, setupRender(t, 2154, tile, setupPoint("a", 652469.02, 6862035.26))))
		assertAt(t, want, setupOnly(t, setupRender(t, 4326, tile, setupPoint("a", lon, lat))))
	})
	t.Run("a Lambert 93 layer works at zoom 0", func(t *testing.T) {
		feature := setupOnly(t, setupRender(t, 2154, Tile{}, setupPoint("a", 652469.02, 6862035.26)))
		assert.Equal(t, map[string]any{"id": "a"}, feature.props)
	})
	t.Run("an EPSG code DuckDB does not know is refused", func(t *testing.T) {
		layer := setupLayer(999999, setupFake(setupBatch("a")).source)
		_, err := shared.Make(context.Background(), layer, Tile{})
		var unknown *UnknownProjectionError
		require.ErrorAs(t, err, &unknown)
		assert.Equal(t, 999999, unknown.SRID)
	})
	t.Run("an object with a coordinate that cannot be converted is left out", func(t *testing.T) {
		layers := setupRender(t, 4326, Tile{}, setupPoint("a", 0, 0), setupPoint("b", 2, 95))
		assert.Equal(t, []string{"a"}, decodeIDs(layers))
	})
}
