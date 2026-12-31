// Package tiles makes the vector tiles of the geometries with DuckDB, from what it is given, and keeps
// those that took long.
package tiles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/turns"
)

const (
	slowTile = 100 * time.Millisecond
	// directAtOnce is how many layers are read directly at once, one by caller so that none waits for
	// another.
	directAtOnce = 8
	staleFor     = 5 * time.Second
)

// ErrUnavailable says no tile can be made: the extension is missing, or the instance stops.
var ErrUnavailable = errors.New("the tiles are unavailable")

// UnknownProjectionError is an EPSG code DuckDB does not know.
type UnknownProjectionError struct{ SRID int }

func (e *UnknownProjectionError) Error() string {
	return fmt.Sprintf("DuckDB does not know the projection EPSG:%d", e.SRID)
}

// Source gives to visit the objects of a window.
type Source func(ctx context.Context, window schema.Window, visit func(schema.TileObject) error) error

// Layer is what a tile is made of: a geometry field of a table, in its projection. Key is the same
// for two sources reading the same records, and Caller for two requests of the same asker, whose
// makings share their places.
type Layer struct {
	Table, Name string
	SRID        int
	// Shape is what the field holds, which says the kind of the objects merged by Source.
	Shape      schema.Shape
	Properties []schema.TileProperty
	Key        string
	Caller     string
	Source     Source
	// Direct replaces Source for objects DuckDB reads itself.
	Direct *Direct
}

// Direct are objects DuckDB reads where they are, on a connection their owner lends and bounds.
type Direct struct {
	Lend func(ctx context.Context, ask func(context.Context, *sql.Conn) error) error
	// Select is the question giving the objects of a window: id, n, geom, xmin, ymin, xmax, ymax,
	// dimension and the properties.
	Select func(window schema.Window) (string, []any)
}

// flightKey is one making: the tile, of the table as it is.
type flightKey struct {
	cacheKey
	at mark
}

// flight is a making under way, given up when nobody waits for it any more.
type flight struct {
	done    chan struct{}
	cancel  context.CancelFunc
	waiters int
	tile    []byte
	err     error
}

// Maker makes the tiles of an instance.
type Maker struct {
	engine *engine
	slots  *turns.Turns
	// files are the places of the layers read directly, one for each caller.
	files *turns.Turns
	// projects are the places of the answers to convert, and units the decimals of the projections read.
	projects *turns.Turns
	units    sync.Map
	// base ends when the maker closes, and every making with it.
	base    context.Context
	stop    context.CancelFunc
	running sync.WaitGroup
	// slow and staleFor are how long a tile takes to be kept, and is given once written.
	slow, staleFor time.Duration

	mu      sync.Mutex
	cache   *cache
	flights map[flightKey]*flight
	closed  bool
}

// New creates a maker keeping its extension and its spilled data in dir. Nothing is opened before the
// first tile.
func New(dir string, logger *slog.Logger) *Maker {
	base, stop := context.WithCancel(context.Background())
	return &Maker{engine: newEngine(dir, logger), slots: turns.New(slots, slots), files: turns.New(directAtOnce, 1),
		projects: turns.New(projecting, projectingEach), base: base, stop: stop,
		slow: slowTile, staleFor: staleFor, cache: newCache(cacheBytes), flights: map[flightKey]*flight{}}
}

// Written makes stale the tiles of the tables written.
func (m *Maker) Written(tables map[string]bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for table := range tables {
		m.cache.written(table, now)
	}
}

// Changed drops the tiles of the tables whose structure changed.
func (m *Maker) Changed(tables []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, table := range tables {
		m.cache.altered(table)
	}
}

// Close gives up every making and releases DuckDB.
func (m *Maker) Close() error {
	m.mu.Lock()
	m.closed = true
	m.stop()
	m.mu.Unlock()
	m.running.Wait()
	return m.engine.Close()
}

// borrow gives DuckDB to a request that is not a tile: the maker does not close before release is called.
func (m *Maker) borrow(ctx context.Context) (_ *sql.DB, release func(), _ error) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, nil, ErrUnavailable
	}
	m.running.Add(1)
	m.mu.Unlock()
	db, err := m.engine.open(ctx, m.base)
	if err != nil {
		m.running.Done()
		return nil, nil, err
	}
	return db, m.running.Done, nil
}

// Turn waits for the turn of a reading beside the tiles of the layers read directly, which have the
// same owner, held until release is called.
func (m *Maker) Turn(ctx context.Context, caller string) (release func(), _ error) {
	return m.files.Take(ctx, caller)
}

// Make returns a tile of a layer, nil when it shows nothing.
func (m *Maker) Make(ctx context.Context, layer Layer, tile Tile) ([]byte, error) {
	held, making, err := m.ask(layer, tile)
	if making == nil {
		return held, err
	}
	select {
	case <-making.done:
		return making.tile, making.err
	case <-ctx.Done():
		m.leave(making)
		return nil, ctx.Err()
	}
}

// ask gives the tile kept, or the making to wait for. A tile written a short while ago is given as it
// was, and made again behind.
func (m *Maker) ask(layer Layer, tile Tile) ([]byte, *flight, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, nil, ErrUnavailable
	}
	key := cacheKey{table: layer.Table, field: layer.Name, filters: layer.Key + signature(layer.Properties),
		tile: tile}
	held := m.cache.get(key)
	switch {
	case held != nil && held.staleAt.IsZero():
		return held.tile, nil, nil
	case held != nil && time.Since(held.staleAt) < m.staleFor:
		if !held.remaking {
			held.remaking = true
			m.join(key, layer)
		}
		return held.tile, nil, nil
	}
	return nil, m.join(key, layer), nil
}

// join waits for the making of a tile, started when none is under way. The caller locks.
func (m *Maker) join(key cacheKey, layer Layer) *flight {
	asked := flightKey{cacheKey: key, at: m.cache.state(key.table).mark}
	making := m.flights[asked]
	if making == nil {
		ctx, cancel := context.WithCancel(m.base)
		making = &flight{done: make(chan struct{}), cancel: cancel}
		m.flights[asked] = making
		m.running.Go(func() {
			defer cancel()
			m.fly(ctx, asked, layer, making)
		})
	}
	making.waiters++
	return making
}

func (m *Maker) leave(making *flight) {
	m.mu.Lock()
	defer m.mu.Unlock()
	making.waiters--
	if making.waiters > 0 {
		return
	}
	making.cancel()
	for key, held := range m.flights {
		if held == making {
			delete(m.flights, key)
		}
	}
}

func (m *Maker) fly(ctx context.Context, asked flightKey, layer Layer, making *flight) {
	tile, started, err := m.build(ctx, layer, asked.tile)
	took := time.Since(started)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.flights[asked] == making {
		delete(m.flights, asked)
	}
	switch {
	case err != nil && m.base.Err() != nil:
		err = ErrUnavailable
	case err != nil && ctx.Err() == nil:
		m.logFailure(asked, err)
	case err == nil && took >= m.slow:
		m.cache.put(asked.cacheKey, tile, asked.at, started)
	case err == nil:
		m.cache.forget(asked.cacheKey, asked.at)
	}
	making.tile, making.err = tile, err
	close(making.done)
}

// logFailure tells of a making nobody may be waiting for.
func (m *Maker) logFailure(asked flightKey, err error) {
	m.engine.logger.Debug("make a tile", "table", asked.table, "field", asked.field, "error", err)
}

// build makes a tile once a slot is free, and tells when its making started.
func (m *Maker) build(ctx context.Context, layer Layer, tile Tile) (content []byte, started time.Time, err error) {
	slots, lend := m.slots, m.lend
	if layer.Direct != nil {
		slots, lend = m.files, layer.Direct.Lend
	}
	release, err := slots.Take(ctx, layer.Caller)
	if err != nil {
		return nil, time.Now(), err
	}
	// Freed as soon as it is given up: DuckDB stops at once, but its driver only returns half a second later.
	kept := context.AfterFunc(ctx, release)
	defer func() {
		if kept() {
			release()
		}
	}()
	started = time.Now()
	err = lend(ctx, func(ctx context.Context, conn *sql.Conn) (err error) {
		started = time.Now()
		content, err = render(ctx, conn, layer, tile)
		return err
	})
	return content, started, err
}

// lend gives a connection of the DuckDB of the maker.
func (m *Maker) lend(ctx context.Context, ask func(context.Context, *sql.Conn) error) (err error) {
	db, err := m.engine.open(ctx, m.base)
	if err != nil {
		return err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("take a connection of DuckDB: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	return ask(ctx, conn)
}
