package store

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/tiles"
)

// Benchmark_Store_Tiles measures tiles made without cache over a million objects spread on mainland
// France. The spatial extension is taken from AMER_DUCKDB_DIR, downloaded there when missing.
func Benchmark_Store_Tiles(b *testing.B) {
	const records, group = 1000000, 10000
	for _, c := range []struct {
		name, shape string
		make        func(*rand.Rand) string
	}{
		{name: "points", shape: "point", make: setupPointText},
		{name: "polygons", shape: "polygon", make: setupPolygonText},
	} {
		b.Run(c.name, func(b *testing.B) {
			s := setupBoxStore(b, setupGeometry("area", c.shape, 4326))
			random := rand.New(rand.NewPCG(1, 2))
			for start := 0; start < records; start += group {
				setupWrite(b, s, func(tx *Tx) error {
					for range group {
						if _, err := tx.Create("items", Record{"area": json.RawMessage(c.make(random))}); err != nil {
							return err
						}
					}
					return nil
				})
			}
			benchTiles(b, s)
		})
	}
}

func benchTiles(b *testing.B, s *Store) {
	maker := tiles.New(setupTilesDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	b.Cleanup(func() { require.NoError(b, maker.Close()) })
	tiled, err := s.Tiled(context.Background(), "items", "area", rules.Who{Administrator: true}, url.Values{})
	require.NoError(b, err)
	for _, c := range []struct {
		name string
		zoom int
	}{{"street z16", 16}, {"street z14", 14}, {"town z11", 11}, {"region z8", 8}, {"densest z7", 7}, {"country z6", 6}, {"country z5", 5}} {
		tile := setupTileAt(c.zoom, 2.5, 46.6)
		b.Run(c.name, func(b *testing.B) {
			var rows, objects int64
			var size, made int
			for b.Loop() {
				rows, objects = 0, 0
				made++
				content, err := maker.Make(context.Background(), tiles.Layer{Table: "items", Name: "area",
					SRID: tiled.SRID, Shape: tiled.Shape, Key: fmt.Sprint(b.Name(), made),
					Source: func(ctx context.Context, window schema.Window, visit func(schema.TileObject) error) error {
						return tiled.Read(ctx, window, func(object schema.TileObject) error {
							rows++
							objects += object.Count
							return visit(object)
						})
					}}, tile)
				require.NoError(b, err)
				size = len(content)
			}
			b.ReportMetric(float64(b.Elapsed().Milliseconds())/float64(b.N), "ms/tile")
			b.ReportMetric(float64(rows), "rows")
			b.ReportMetric(float64(objects), "records")
			b.ReportMetric(float64(size)/1024, "KiB")
		})
	}
}

func setupTilesDir() string {
	if dir := os.Getenv("AMER_DUCKDB_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(os.TempDir(), "amer-duckdb")
}

func setupTileAt(zoom int, lon, lat float64) tiles.Tile {
	side := float64(int(1) << zoom)
	radians := lat * math.Pi / 180
	return tiles.Tile{Z: zoom, X: int((lon + 180) / 360 * side),
		Y: int((1 - math.Asinh(math.Tan(radians))/math.Pi) / 2 * side)}
}

func setupPlace(random *rand.Rand) (float64, float64) {
	return -4.8 + random.Float64()*13, 42.3 + random.Float64()*8.8
}

func setupPointText(random *rand.Rand) string {
	x, y := setupPlace(random)
	return fmt.Sprintf(`{"type":"Point","coordinates":[%.6f,%.6f]}`, x, y)
}

// setupPolygonText is a ring of 12 positions, 20 to 200 metres around.
func setupPolygonText(random *rand.Rand) string {
	x, y := setupPlace(random)
	radius := 0.0002 + random.Float64()*0.0018
	ring := make([]string, 0, 13)
	for i := range 12 {
		angle := float64(i%11) / 11 * 2 * math.Pi
		ring = append(ring, fmt.Sprintf("[%.6f,%.6f]", x+radius*math.Cos(angle), y+radius*math.Sin(angle)))
	}
	return `{"type":"Polygon","coordinates":[[` + strings.Join(ring, ",") + `]]}`
}
