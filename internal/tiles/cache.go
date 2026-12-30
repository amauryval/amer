package tiles

import (
	"container/list"
	"time"
)

const (
	cacheBytes = 64 << 20
	// entryBytes is what an entry takes besides its tile, about.
	entryBytes = 256
)

type cacheKey struct {
	table, field, filters string
	tile                  Tile
}

// entry is a tile kept: fresh while staleAt is zero.
type entry struct {
	key     cacheKey
	tile    []byte
	mark    mark
	staleAt time.Time
	// remaking says it was asked to be made again, once.
	remaking bool
	place    *list.Element
}

// mark is where a table stands: written counts what changed its records, altered its structure.
type mark struct{ written, altered uint64 }

type tableState struct {
	mark
	fresh map[*entry]struct{}
}

// cache keeps the tiles that took long, the least recently asked leaving first. Its user locks.
type cache struct {
	limit   int
	size    int
	entries map[cacheKey]*entry
	recent  *list.List
	tables  map[string]*tableState
}

func newCache(limit int) *cache {
	return &cache{limit: limit, entries: map[cacheKey]*entry{}, recent: list.New(), tables: map[string]*tableState{}}
}

func (c *cache) state(table string) *tableState {
	state := c.tables[table]
	if state == nil {
		state = &tableState{fresh: map[*entry]struct{}{}}
		c.tables[table] = state
	}
	return state
}

func (c *cache) get(key cacheKey) *entry {
	found := c.entries[key]
	if found != nil {
		c.recent.MoveToFront(found.place)
	}
	return found
}

// put keeps a tile made from the table as it was at, which started then; one written since is stale
// from the start of its making.
func (c *cache) put(key cacheKey, tile []byte, at mark, started time.Time) {
	state := c.state(key.table)
	if state.altered != at.altered {
		return
	}
	if held := c.entries[key]; held != nil {
		if held.mark.written > at.written {
			return
		}
		c.remove(held)
	}
	kept := &entry{key: key, tile: tile, mark: at}
	if state.written == at.written {
		state.fresh[kept] = struct{}{}
	} else {
		kept.staleAt = started
	}
	kept.place = c.recent.PushFront(kept)
	c.entries[key] = kept
	c.size += len(tile) + entryBytes
	for c.size > c.limit {
		c.remove(c.recent.Back().Value.(*entry))
	}
}

// forget drops the tile of a key, one made again being no longer slow.
func (c *cache) forget(key cacheKey, at mark) {
	if held := c.entries[key]; held != nil && held.mark.written <= at.written {
		c.remove(held)
	}
}

func (c *cache) remove(held *entry) {
	c.recent.Remove(held.place)
	delete(c.entries, held.key)
	delete(c.state(held.key.table).fresh, held)
	c.size -= len(held.tile) + entryBytes
}

func (c *cache) written(table string, now time.Time) {
	state := c.state(table)
	state.written++
	for held := range state.fresh {
		held.staleAt = now
	}
	clear(state.fresh)
}

// altered drops the tiles of a table whose structure changed.
func (c *cache) altered(table string) {
	for _, held := range c.entries {
		if held.key.table == table {
			c.remove(held)
		}
	}
	state := c.state(table)
	state.written++
	state.altered++
}
