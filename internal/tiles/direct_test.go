package tiles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/turns"
)

type lendFunc = func(context.Context, func(context.Context, *sql.Conn) error) error

func setupPointRow(id, n, x, y int, values ...string) string {
	row := fmt.Sprintf("SELECT %[1]d::BIGINT, %[2]d::BIGINT, NULL::GEOMETRY, "+
		"%[3]d::DOUBLE, %[4]d::DOUBLE, %[3]d::DOUBLE, %[4]d::DOUBLE, 0", id, n, x, y)
	for _, value := range values {
		row += ", " + value
	}
	return row
}

func setupDirect(lend lendFunc, rows ...string) *Direct {
	query := strings.Join(rows, " UNION ALL ")
	return &Direct{Lend: lend, Select: func(schema.Window) (string, []any) { return query, nil }}
}

func setupDirectLayer(srid int, direct *Direct, properties []schema.TileProperty) Layer {
	layer := setupLayer(srid, nil)
	layer.Properties, layer.Direct = properties, direct
	return layer
}

func setupDirectRender(t *testing.T, srid int, tile Tile, properties []schema.TileProperty,
	rows ...string) []decodedLayer {
	t.Helper()
	return decodeTile(setupMake(t, shared, setupDirectLayer(srid, setupDirect(shared.lend, rows...), properties), tile))
}

func awaitClosed(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(awaitFor):
		t.Fatal("the making never started")
	}
}

func Test_Direct_Render(t *testing.T) {
	zoomed := Tile{Z: 18, X: 1 << 17, Y: 1 << 17}
	t.Run("an object carries its row as a number and nothing else", func(t *testing.T) {
		layers := setupDirectRender(t, 3857, Tile{}, nil, setupPointRow(7, 1, 0, 0))
		assert.Equal(t, map[string]any{"row": int64(7)}, setupOnly(t, layers).props)
	})
	t.Run("a merged object carries its count and the lowest row", func(t *testing.T) {
		layers := setupDirectRender(t, 3857, Tile{}, nil,
			setupPointRow(1, 1, 1000, 1000), setupPointRow(2, 1, 2000, 2000))
		assert.Equal(t, map[string]any{"row": int64(1), "count": int64(2)}, setupOnly(t, layers).props)
	})
	t.Run("a row standing for several records carries their count", func(t *testing.T) {
		layers := setupDirectRender(t, 3857, Tile{}, nil, setupPointRow(7, 3, 0, 0))
		assert.Equal(t, map[string]any{"row": int64(7), "count": int64(3)}, setupOnly(t, layers).props)
	})
	t.Run("the properties asked are in the tile with their types", func(t *testing.T) {
		layers := setupDirectRender(t, 3857, zoomed, propertiesTyped,
			setupPointRow(1, 1, 10, -10, "'x'::VARCHAR", "3::HUGEINT", "1.5::DOUBLE", "true"))
		assert.Equal(t, map[string]any{"row": int64(1), "t": "x", "n": int64(3), "d": 1.5, "b": true},
			setupOnly(t, layers).props)
	})
	t.Run("a property named as a value of the query is harmless", func(t *testing.T) {
		layers := setupDirectRender(t, 3857, zoomed, []schema.TileProperty{{Name: "$layer", Type: schema.Text}},
			setupPointRow(1, 1, 10, -10, "'x'::VARCHAR"))
		assert.Equal(t, map[string]any{"row": int64(1), "$layer": "x"}, setupOnly(t, layers).props)
	})
	t.Run("a property name holding a quote is harmless", func(t *testing.T) {
		layers := setupDirectRender(t, 3857, zoomed, []schema.TileProperty{{Name: "it's", Type: schema.Text}},
			setupPointRow(1, 1, 10, -10, "'x'::VARCHAR"))
		assert.Equal(t, map[string]any{"row": int64(1), "it's": "x"}, setupOnly(t, layers).props)
	})
}

func Test_Direct_Integers(t *testing.T) {
	zoomed := Tile{Z: 18, X: 1 << 17, Y: 1 << 17}
	cases := []struct {
		name string
		rows []string
		want []map[string]any
	}{
		{name: "an integer beyond 2^53 makes the field texts for the tile",
			rows: []string{setupPointRow(1, 1, 10, -10, "CAST('9007199254740993' AS HUGEINT)"),
				setupPointRow(2, 1, 20, -20, "7::HUGEINT")},
			want: []map[string]any{{"row": int64(1), "n": "9007199254740993"}, {"row": int64(2), "n": "7"}}},
		{name: "a negative integer beyond -2^53 makes the field texts for the tile",
			rows: []string{setupPointRow(1, 1, 10, -10, "CAST('-9007199254740993' AS HUGEINT)"),
				setupPointRow(2, 1, 20, -20, "7::HUGEINT")},
			want: []map[string]any{{"row": int64(1), "n": "-9007199254740993"}, {"row": int64(2), "n": "7"}}},
		{name: "an integer beyond 64 bits makes the field texts for the tile",
			rows: []string{setupPointRow(1, 1, 10, -10, "CAST('18446744073709551616' AS HUGEINT)"),
				setupPointRow(2, 1, 20, -20, "7::HUGEINT")},
			want: []map[string]any{{"row": int64(1), "n": "18446744073709551616"}, {"row": int64(2), "n": "7"}}},
		{name: "integers of plus and minus 2^53 stay numbers",
			rows: []string{setupPointRow(1, 1, 10, -10, "CAST('9007199254740992' AS HUGEINT)"),
				setupPointRow(2, 1, 20, -20, "CAST('-9007199254740992' AS HUGEINT)")},
			want: []map[string]any{{"row": int64(1), "n": int64(1 << 53)}, {"row": int64(2), "n": int64(-(1 << 53))}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			layers := setupDirectRender(t, 3857, zoomed, propertiesInteger, c.rows...)
			assert.ElementsMatch(t, c.want, propsOf(layers))
		})
	}
}

func Test_Direct_Heavy(t *testing.T) {
	layers := setupDirectRender(t, 3857, Tile{}, propertiesText,
		fmt.Sprintf("SELECT 1::BIGINT, 1::BIGINT, ST_GeomFromGeoJSON('%s'), 0::DOUBLE, 0::DOUBLE, 0::DOUBLE, 0::DOUBLE, 2, repeat('x', 1200000)",
			geometryLargeSquare),
		setupPointRow(2, 1, 1000, 1000, "'small'::VARCHAR"),
		setupPointRow(3, 1, 2000, 2000, "'small'::VARCHAR"))
	require.Len(t, layers, 1)
	var weights []int64
	for _, feature := range layers[0].features {
		assert.NotContains(t, feature.props, "t")
		assert.Contains(t, feature.props, "row")
		weights = append(weights, feature.weight())
	}
	assert.ElementsMatch(t, []int64{1, 2}, weights)
}

func Test_Direct_Projection(t *testing.T) {
	layers := setupDirectRender(t, 4326, Tile{}, nil,
		setupPointRow(1, 1, 0, 0),
		"SELECT 2::BIGINT, 1::BIGINT, ST_GeomFromText('POINT(2 95)'), 0::DOUBLE, 0::DOUBLE, 0::DOUBLE, 0::DOUBLE, 2")
	assert.Equal(t, []map[string]any{{"row": int64(1)}}, propsOf(layers))
}

func Test_Direct_Lend(t *testing.T) {
	t.Run("an error of lend is returned, not kept, and the next making asks again", func(t *testing.T) {
		m := setupMaker(t)
		lendErr := errors.New("no connection")
		var calls atomic.Int64
		lend := func(ctx context.Context, ask func(context.Context, *sql.Conn) error) error {
			if calls.Add(1) == 1 {
				return lendErr
			}
			return m.lend(ctx, ask)
		}
		layer := setupDirectLayer(3857, setupDirect(lend, setupPointRow(1, 1, 0, 0)), nil)
		_, err := m.Make(setupTimed(t), layer, Tile{})
		require.ErrorIs(t, err, lendErr)
		layers := decodeTile(setupMake(t, m, layer, Tile{}))
		assert.Equal(t, []map[string]any{{"row": int64(1)}}, propsOf(layers))
		assert.Equal(t, int64(2), calls.Load())
	})
}

func Test_Direct_Turn(t *testing.T) {
	t.Run("a layer read directly waits for the turn its caller holds", func(t *testing.T) {
		m := setupMaker(t)
		held, err := m.Turn(setupTimed(t), "a")
		require.NoError(t, err)
		var lends atomic.Int64
		lend := func(ctx context.Context, ask func(context.Context, *sql.Conn) error) error {
			lends.Add(1)
			return m.lend(ctx, ask)
		}
		layer := setupDirectLayer(3857, setupDirect(lend, setupPointRow(1, 1, 0, 0)), nil)
		layer.Caller = "a"
		ctx := setupTimed(t)
		errs := make(chan error, 1)
		go func() {
			_, err := m.Make(ctx, layer, Tile{})
			errs <- err
		}()
		awaitQueued(t, m.files, "a", 1)
		assert.Zero(t, lends.Load())
		held()
		awaitErrs(t, errs, 1)
		assert.Equal(t, int64(1), lends.Load())
	})
	t.Run("a layer read directly waits while another one of its caller holds the turn", func(t *testing.T) {
		m := setupMaker(t)
		entered, release := make(chan struct{}), make(chan struct{})
		holding := setupDirectLayer(3857, setupDirect(func(ctx context.Context, ask func(context.Context, *sql.Conn) error) error {
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
			return m.lend(ctx, ask)
		}, setupPointRow(1, 1, 0, 0)), nil)
		holding.Caller = "a"
		waiting := setupDirectLayer(3857, setupDirect(m.lend, setupPointRow(2, 1, 0, 0)), nil)
		waiting.Caller, waiting.Key = "a", "other"
		ctx := setupTimed(t)
		errs := make(chan error, 2)
		go func() {
			_, err := m.Make(ctx, holding, Tile{})
			errs <- err
		}()
		awaitClosed(t, entered)
		go func() {
			_, err := m.Make(ctx, waiting, Tile{})
			errs <- err
		}()
		awaitQueued(t, m.files, "a", 1)
		close(release)
		awaitErrs(t, errs, 2)
	})
	t.Run("a making given up frees the turn of its caller at once, while its reading has not returned", func(t *testing.T) {
		m := setupMaker(t)
		entered, release := make(chan struct{}), make(chan struct{})
		stop := sync.OnceFunc(func() { close(release) })
		t.Cleanup(stop)
		ignoring := setupDirectLayer(3857, setupDirect(func(ctx context.Context, ask func(context.Context, *sql.Conn) error) error {
			close(entered)
			<-release
			return ctx.Err()
		}, setupPointRow(1, 1, 0, 0)), nil)
		ignoring.Caller = "a"
		cancellable, cancel := context.WithCancel(context.Background())
		errs := make(chan error, 2)
		go func() {
			_, err := m.Make(cancellable, ignoring, Tile{})
			errs <- err
		}()
		awaitClosed(t, entered)
		cancel()
		select {
		case err := <-errs:
			require.ErrorIs(t, err, context.Canceled)
		case <-time.After(awaitFor):
			t.Fatal("the making was not given up")
		}
		entered2 := make(chan struct{})
		next := setupDirectLayer(3857, setupDirect(func(context.Context, func(context.Context, *sql.Conn) error) error {
			close(entered2)
			return errors.New("no connection")
		}, setupPointRow(2, 1, 0, 0)), nil)
		next.Caller, next.Key = "a", "other"
		ctx := setupTimed(t)
		go func() {
			_, err := m.Make(ctx, next, Tile{})
			errs <- err
		}()
		awaitClosed(t, entered2)
		stop()
		m.running.Wait()
		held, err := m.Turn(setupTimed(t), "a")
		require.NoError(t, err)
		queued := setupTimed(t)
		go func() {
			_, _ = m.Turn(queued, "a")
		}()
		awaitQueued(t, m.files, "a", 1)
		held()
	})
	t.Run("a layer read from the source is made while a turn is held", func(t *testing.T) {
		m := setupMaker(t)
		held, err := m.Turn(setupTimed(t), "a")
		require.NoError(t, err)
		content, err := m.Make(setupTimed(t), setupLayer(3857, setupFake(setupBatch("a")).source), Tile{})
		require.NoError(t, err)
		held()
		assert.Equal(t, []string{"a"}, decodeIDs(decodeTile(content)))
	})
}

func awaitQueued(t *testing.T, tn *turns.Turns, caller string, n int) {
	t.Helper()
	require.Eventually(t, func() bool { return tn.Waiting(caller) == n }, awaitFor, time.Millisecond)
}
