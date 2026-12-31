package tiles

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

var shared *Maker

func TestMain(m *testing.M) {
	shared = New(setupTilesDir(), setupLogger())
	shared.slow = time.Hour
	code := m.Run()
	if err := shared.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}

type fakeSource struct {
	calls   atomic.Int64
	batches [][]schema.TileObject
	entered chan context.Context
	release chan struct{}
}

func setupFake(batches ...[]schema.TileObject) *fakeSource {
	return &fakeSource{batches: batches, entered: make(chan context.Context, 16)}
}

func (f *fakeSource) source(ctx context.Context, _ schema.Window, visit func(schema.TileObject) error) error {
	call := int(f.calls.Add(1))
	f.entered <- ctx
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	for _, object := range f.batches[min(call, len(f.batches))-1] {
		if err := visit(object); err != nil {
			return err
		}
	}
	return nil
}

func setupTilesDir() string {
	if dir := os.Getenv("AMER_DUCKDB_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(os.TempDir(), "amer-duckdb")
}

func setupLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func setupMaker(t *testing.T) *Maker {
	t.Helper()
	m := New(setupTilesDir(), setupLogger())
	m.slow, m.staleFor = 0, time.Hour
	t.Cleanup(func() { require.NoError(t, m.Close()) })
	return m
}

func setupNoExtensions(t *testing.T) *Maker {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "extensions"), []byte("x"), 0o600))
	m := New(dir, setupLogger())
	t.Cleanup(func() { require.NoError(t, m.Close()) })
	return m
}

func setupLayer(srid int, source Source) Layer {
	return Layer{Table: "items", Name: "a", SRID: srid, Source: source}
}

func setupPoint(id string, x, y float64) schema.TileObject {
	return schema.TileObject{ID: id, Count: 1, Box: schema.Box{XMin: x, XMax: x, YMin: y, YMax: y}}
}

func setupShape(id, geometry string) schema.TileObject {
	return schema.TileObject{ID: id, Count: 1, Geometry: geometry}
}

func setupBatch(id string) []schema.TileObject {
	return []schema.TileObject{setupPoint(id, 0, 0)}
}

func setupMake(t *testing.T, m *Maker, layer Layer, tile Tile) []byte {
	t.Helper()
	content, err := m.Make(context.Background(), layer, tile)
	require.NoError(t, err)
	return content
}

func Test_Maker_Make(t *testing.T) {
	cases := []struct {
		name    string
		tile    Tile
		objects []schema.TileObject
		wantIDs []string
	}{
		{name: "a point of the tile", objects: setupBatch("a"), wantIDs: []string{"a"}},
		{name: "a tile holding no object is nil"},
		{name: "an object beside the tile is left out", tile: Tile{Z: 2},
			objects: []schema.TileObject{setupPoint("a", 1e7, 1e7)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			content, err := shared.Make(context.Background(), setupLayer(3857, setupFake(c.objects).source), c.tile)
			require.NoError(t, err)
			if c.wantIDs == nil {
				assert.Nil(t, content)
				return
			}
			assert.Equal(t, c.wantIDs, decodeIDs(decodeTile(content)))
		})
	}
}

func Test_Maker_Make_Cache(t *testing.T) {
	cases := []struct {
		name      string
		slow      time.Duration
		wantCalls int64
	}{
		{name: "a tile slower than slow is kept", slow: 0, wantCalls: 1},
		{name: "a tile faster than slow is not kept", slow: time.Hour, wantCalls: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := setupMaker(t)
			m.slow = c.slow
			f := setupFake(setupBatch("a"))
			layer := setupLayer(3857, f.source)
			first := setupMake(t, m, layer, Tile{})
			assert.Equal(t, first, setupMake(t, m, layer, Tile{}))
			assert.Equal(t, c.wantCalls, f.calls.Load())
		})
	}
}

func Test_Maker_Written(t *testing.T) {
	t.Run("a written tile is given as it was while it is made again", func(t *testing.T) {
		m := setupMaker(t)
		f := setupFake(setupBatch("a"), setupBatch("b"))
		layer := setupLayer(3857, f.source)
		first := setupMake(t, m, layer, Tile{})
		awaitEntered(t, f, nil)
		m.Written(map[string]bool{"items": true})
		f.release = make(chan struct{})
		assert.Equal(t, first, setupMake(t, m, layer, Tile{}))
		awaitEntered(t, f, nil)
		assert.Equal(t, first, setupMake(t, m, layer, Tile{}))
		close(f.release)
		m.running.Wait()
		assert.Equal(t, []string{"b"}, decodeIDs(decodeTile(setupMake(t, m, layer, Tile{}))))
		assert.Equal(t, int64(2), f.calls.Load())
	})
	t.Run("past staleFor, the new tile is given", func(t *testing.T) {
		m := setupMaker(t)
		m.staleFor = 0
		f := setupFake(setupBatch("a"), setupBatch("b"))
		layer := setupLayer(3857, f.source)
		setupMake(t, m, layer, Tile{})
		m.Written(map[string]bool{"items": true})
		assert.Equal(t, []string{"b"}, decodeIDs(decodeTile(setupMake(t, m, layer, Tile{}))))
		assert.Equal(t, int64(2), f.calls.Load())
	})
	t.Run("another table is not stale", func(t *testing.T) {
		m := setupMaker(t)
		f := setupFake(setupBatch("a"))
		layer := setupLayer(3857, f.source)
		first := setupMake(t, m, layer, Tile{})
		m.Written(map[string]bool{"other": true})
		assert.Equal(t, first, setupMake(t, m, layer, Tile{}))
		assert.Equal(t, int64(1), f.calls.Load())
	})
}

func Test_Maker_Changed(t *testing.T) {
	m := setupMaker(t)
	f := setupFake(setupBatch("a"), setupBatch("b"))
	items := setupLayer(3857, f.source)
	other := items
	other.Table = "other"
	first := setupMake(t, m, items, Tile{})
	kept := setupMake(t, m, other, Tile{})
	m.Changed([]string{"items"})
	assert.Equal(t, []string{"a"}, decodeIDs(decodeTile(first)))
	assert.Equal(t, []string{"b"}, decodeIDs(decodeTile(setupMake(t, m, items, Tile{}))))
	assert.Equal(t, kept, setupMake(t, m, other, Tile{}))
	assert.Equal(t, int64(3), f.calls.Load())
}

func Test_Maker_Make_Concurrent(t *testing.T) {
	m := setupMaker(t)
	f := setupFake(setupBatch("a"))
	f.release = make(chan struct{})
	layer := setupLayer(3857, f.source)
	const askers = 8
	contents := make([][]byte, askers)
	errs := make([]error, askers)
	var wg sync.WaitGroup
	ask := func(i int) {
		wg.Go(func() { contents[i], errs[i] = m.Make(context.Background(), layer, Tile{}) })
	}
	ask(0)
	<-f.entered
	for i := 1; i < askers; i++ {
		ask(i)
	}
	close(f.release)
	wg.Wait()
	for i := range askers {
		require.NoError(t, errs[i])
		assert.Equal(t, contents[0], contents[i])
	}
	assert.Equal(t, int64(1), f.calls.Load())
}

const awaitFor = 10 * time.Second

func setupTimed(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), awaitFor)
	t.Cleanup(cancel)
	return ctx
}

func awaitEntered(t *testing.T, f *fakeSource, result <-chan error) context.Context {
	t.Helper()
	select {
	case ctx := <-f.entered:
		return ctx
	case err := <-result:
		t.Fatalf("making ended before reading the source: %v", err)
	case <-time.After(awaitFor):
		t.Fatal("the making never started")
	}
	return nil
}

func awaitErrs(t *testing.T, errs <-chan error, n int) {
	t.Helper()
	for range n {
		select {
		case err := <-errs:
			require.NoError(t, err)
		case <-time.After(awaitFor):
			t.Fatal("a making never ended")
		}
	}
}

func setupBatchWith(properties []schema.TileProperty) []schema.TileObject {
	object := setupPoint("a", 0, 0)
	for range properties {
		object.Values = append(object.Values, "x")
	}
	return []schema.TileObject{object}
}

func Test_Maker_Make_Apart(t *testing.T) {
	cases := []struct {
		name       string
		key        string
		properties []schema.TileProperty
		wantCalls  int64
	}{
		{name: "two callers of the same key share the making", properties: propertiesText, wantCalls: 1},
		{name: "the same key with other properties makes its own", wantCalls: 2},
		{name: "another key makes its own", key: "other", properties: propertiesText, wantCalls: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := setupMaker(t)
			first := setupFake(setupBatchWith(propertiesText))
			first.release = make(chan struct{})
			firstLayer := setupLayer(3857, first.source)
			firstLayer.Properties = propertiesText
			second := setupFake(setupBatchWith(c.properties))
			secondLayer := setupLayer(3857, second.source)
			secondLayer.Key, secondLayer.Properties = c.key, c.properties
			errs := make(chan error, 2)
			go func() {
				_, err := m.Make(context.Background(), firstLayer, Tile{})
				errs <- err
			}()
			awaitEntered(t, first, errs)
			go func() {
				_, err := m.Make(context.Background(), secondLayer, Tile{})
				errs <- err
			}()
			close(first.release)
			awaitErrs(t, errs, 2)
			assert.Equal(t, c.wantCalls, first.calls.Load()+second.calls.Load())
		})
	}
}

func Test_Maker_Make_Cancel(t *testing.T) {
	t.Run("alone, the making is cancelled", func(t *testing.T) {
		m := setupMaker(t)
		f := setupFake(setupBatch("a"))
		f.release = make(chan struct{})
		layer := setupLayer(3857, f.source)
		cancellable, cancel := context.WithCancel(context.Background())
		defer cancel()
		result := make(chan error, 1)
		go func() {
			_, err := m.Make(cancellable, layer, Tile{})
			result <- err
		}()
		sourceCtx := awaitEntered(t, f, result)
		cancel()
		require.ErrorIs(t, <-result, context.Canceled)
		require.ErrorIs(t, sourceCtx.Err(), context.Canceled)
	})
	t.Run("another waiting, the making goes on", func(t *testing.T) {
		m := setupMaker(t)
		f := setupFake(setupBatch("a"))
		f.release = make(chan struct{})
		layer := setupLayer(3857, f.source)
		result := make(chan error, 1)
		var content []byte
		go func() {
			var err error
			content, err = m.Make(context.Background(), layer, Tile{})
			result <- err
		}()
		sourceCtx := awaitEntered(t, f, result)
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		_, leftErr := m.Make(cancelled, layer, Tile{})
		require.ErrorIs(t, leftErr, context.Canceled)
		require.NoError(t, sourceCtx.Err())
		close(f.release)
		require.NoError(t, <-result)
		assert.Equal(t, []string{"a"}, decodeIDs(decodeTile(content)))
		assert.Equal(t, int64(1), f.calls.Load())
	})
}

func Test_Maker_Close(t *testing.T) {
	t.Run("a making under way ends unavailable", func(t *testing.T) {
		m := setupMaker(t)
		f := setupFake(setupBatch("a"))
		f.release = make(chan struct{})
		layer := setupLayer(3857, f.source)
		result := make(chan error, 1)
		go func() {
			_, err := m.Make(context.Background(), layer, Tile{})
			result <- err
		}()
		awaitEntered(t, f, result)
		require.NoError(t, m.Close())
		require.ErrorIs(t, <-result, ErrUnavailable)
	})
	t.Run("a tile asked after the close is unavailable", func(t *testing.T) {
		m := setupMaker(t)
		require.NoError(t, m.Close())
		_, err := m.Make(context.Background(), setupLayer(3857, setupFake(setupBatch("a")).source), Tile{})
		require.ErrorIs(t, err, ErrUnavailable)
	})
	t.Run("a kept tile is forgotten at the stop", func(t *testing.T) {
		m := setupMaker(t)
		f := setupFake(setupBatch("a"))
		layer := setupLayer(3857, f.source)
		setupMake(t, m, layer, Tile{})
		require.NoError(t, m.Close())
		setupMake(t, setupMaker(t), layer, Tile{})
		assert.Equal(t, int64(2), f.calls.Load())
	})
}

func Test_Maker_Make_Unavailable(t *testing.T) {
	m := setupNoExtensions(t)
	f := setupFake(setupBatch("a"))
	layer := setupLayer(3857, f.source)
	for range 2 {
		_, err := m.Make(context.Background(), layer, Tile{})
		require.ErrorIs(t, err, ErrUnavailable)
	}
	assert.Equal(t, int64(0), f.calls.Load())
}
