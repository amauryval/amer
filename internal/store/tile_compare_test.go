package store

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/tiles"
)

// Run one renderer and one shape per process to measure its peak RSS separately.
func Test_Store_CompareTiles(t *testing.T) {
	renderer := os.Getenv("AMER_TILE_RENDERER")
	if renderer == "" {
		t.Skip("set AMER_TILE_RENDERER to amer or direct")
	}
	shape := os.Getenv("AMER_TILE_SHAPE")
	require.Contains(t, []string{"point", "polygon"}, shape)
	geometry := setupPointText
	if shape == "polygon" {
		geometry = setupPolygonText
	}
	dir, err := os.MkdirTemp(os.Getenv("AMER_BENCH_DIR"), "amer-tiles-")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	var render func(tiles.Tile) []byte
	switch renderer {
	case "amer":
		render = setupAmerComparison(t, dir, shape, geometry)
	case "direct":
		render = setupDirectComparison(t, dir, geometry)
	default:
		t.Fatal("unknown tile renderer", renderer)
	}
	for _, zoom := range []int{16, 11, 8, 6} {
		tile := setupTileAt(zoom, 2.5, 46.6)
		for attempt := range 4 {
			start := time.Now()
			content := render(tile)
			elapsed := time.Since(start)
			if zoom < 16 {
				require.NotEmpty(t, content)
			}
			t.Logf("%s %s z%d/%d/%d attempt=%d elapsed=%s bytes=%d",
				renderer, shape, tile.Z, tile.X, tile.Y, attempt+1, elapsed, len(content))
		}
	}
}

const comparisonRows = 1_000_000

func setupAmerComparison(t *testing.T, dir, shape string, geometry func(*rand.Rand) string) func(tiles.Tile) []byte {
	options := setupChangeOptions(t)
	options.Dir = dir
	s := setupStore(t, options)
	setupApply(t, s, "items", setupGeometry("area", shape, 4326))
	random := rand.New(rand.NewPCG(1, 2))
	for range comparisonRows / 10_000 {
		setupWrite(t, s, func(tx *Tx) error {
			for range 10_000 {
				if _, err := tx.Create("items", Record{"area": json.RawMessage(geometry(random))}); err != nil {
					return err
				}
			}
			return nil
		})
	}
	maker := tiles.New(setupTilesDir(), slog.New(slog.DiscardHandler))
	t.Cleanup(func() { require.NoError(t, maker.Close()) })
	layer, err := s.Tiled(t.Context(), "items", "area", rules.Who{Administrator: true}, url.Values{})
	require.NoError(t, err)
	i := 0
	return func(tile tiles.Tile) []byte {
		i++
		content, err := maker.Make(t.Context(), tiles.Layer{Table: "items", Name: "area",
			SRID: layer.SRID, Shape: layer.Shape, Key: strconv.Itoa(i), Source: layer.Read}, tile)
		require.NoError(t, err)
		return content
	}
}

func setupDirectComparison(t *testing.T, dir string, geometry func(*rand.Rand) string) func(tiles.Tile) []byte {
	fixture := writeComparisonCSV(t, dir, geometry)
	engine := duck.New(duck.Options{
		Extensions: filepath.Join(setupTilesDir(), "extensions"),
		Temporary:  filepath.Join(dir, "spill"), Memory: "1GB",
		Threads: max(1, runtime.NumCPU()/2), Connections: 1, Spatial: true,
		Settings: []string{"SET allowed_directories = [" + duck.Literal(dir) + "]"},
	}, slog.New(slog.DiscardHandler))
	t.Cleanup(func() { require.NoError(t, engine.Close()) })
	db, err := engine.Open(t.Context(), t.Context())
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `CREATE TABLE items AS
		SELECT row_number() OVER () AS id,
			ST_Transform(ST_GeomFromGeoJSON(geo), 'EPSG:4326', 'EPSG:3857', always_xy := true) AS geom
		FROM read_csv(?, columns = {'geo': 'VARCHAR'})`, fixture)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE INDEX spatial_items ON items USING RTREE (geom)")
	require.NoError(t, err)
	return func(tile tiles.Tile) []byte {
		content, err := directComparisonTile(t.Context(), db, tile)
		require.NoError(t, err)
		return content
	}
}

func writeComparisonCSV(t *testing.T, dir string, geometry func(*rand.Rand) string) string {
	file, err := os.Create(filepath.Join(dir, "fixture.csv"))
	require.NoError(t, err)
	defer func() { require.NoError(t, file.Close()) }()
	writer := csv.NewWriter(file)
	require.NoError(t, writer.Write([]string{"geo"}))
	random := rand.New(rand.NewPCG(1, 2))
	for range comparisonRows {
		if err := writer.Write([]string{geometry(random)}); err != nil {
			t.Fatal(err)
		}
	}
	writer.Flush()
	require.NoError(t, writer.Error())
	return file.Name()
}

// This reproduces the direct tile query in GoGeoServer's internal/darow/engine/geo.go.
func directComparisonTile(ctx context.Context, db *sql.DB, tile tiles.Tile) ([]byte, error) {
	const origin = 20037508.342789244
	span := 2 * origin / float64(int(1)<<tile.Z)
	x, y := -origin+float64(tile.X)*span, origin-float64(tile.Y)*span
	envelope := fmt.Sprintf("ST_MakeEnvelope(%v, %v, %v, %v)", x, y-span, x+span, y)
	query := fmt.Sprintf(`SELECT ST_AsMVT({'geom': geom, 'id': id}, 'area', 4096, 'geom', 'id')
		FROM (SELECT TRY(ST_AsMVTGeom(ST_Simplify(geom, ?), ST_Extent(%[1]s))) AS geom, id
			FROM items WHERE ST_Intersects_Extent(items.geom, %[1]s))
		WHERE geom IS NOT NULL`, envelope)
	var content []byte
	err := db.QueryRowContext(ctx, query, span/4096).Scan(&content)
	return content, err
}
