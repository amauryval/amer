package tiles

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupKey(table string, x int) cacheKey {
	return cacheKey{table: table, field: "a", tile: Tile{Z: 2, X: x}}
}

func Test_Cache_Evict(t *testing.T) {
	c := newCache(2 * (100 + entryBytes))
	first, second, third := setupKey("items", 0), setupKey("items", 1), setupKey("items", 2)
	c.put(first, make([]byte, 100), mark{}, time.Time{})
	c.put(second, make([]byte, 100), mark{}, time.Time{})
	require.NotNil(t, c.get(first))
	c.put(third, make([]byte, 100), mark{}, time.Time{})
	assert.Nil(t, c.get(second))
	assert.NotNil(t, c.get(first))
	assert.NotNil(t, c.get(third))
	assert.Equal(t, 2*(100+entryBytes), c.size)
}

func Test_Cache_Put(t *testing.T) {
	t.Run("a tile made before an alteration is not kept", func(t *testing.T) {
		c := newCache(cacheBytes)
		key := setupKey("items", 0)
		c.altered("items")
		c.put(key, []byte{1}, mark{}, time.Time{})
		assert.Nil(t, c.get(key))
	})
	t.Run("a tile made before a write is stale from the start of its making", func(t *testing.T) {
		c := newCache(cacheBytes)
		key := setupKey("items", 0)
		started := time.Now()
		c.written("items", time.Now())
		c.put(key, []byte{1}, mark{}, started)
		require.NotNil(t, c.get(key))
		assert.Equal(t, started, c.get(key).staleAt)
	})
	t.Run("an older tile does not replace a newer one", func(t *testing.T) {
		c := newCache(cacheBytes)
		key := setupKey("items", 0)
		c.put(key, []byte{2}, mark{written: 2}, time.Time{})
		c.put(key, []byte{1}, mark{written: 1}, time.Time{})
		require.NotNil(t, c.get(key))
		assert.Equal(t, []byte{2}, c.get(key).tile)
	})
}

func Test_Cache_Written(t *testing.T) {
	c := newCache(cacheBytes)
	written, other := setupKey("items", 0), setupKey("other", 0)
	c.put(written, []byte{1}, mark{}, time.Time{})
	c.put(other, []byte{1}, mark{}, time.Time{})
	now := time.Now()
	c.written("items", now)
	require.NotNil(t, c.get(written))
	require.NotNil(t, c.get(other))
	assert.Equal(t, now, c.get(written).staleAt)
	assert.True(t, c.get(other).staleAt.IsZero())
}

func Test_Cache_Altered(t *testing.T) {
	c := newCache(cacheBytes)
	changed, other := setupKey("items", 0), setupKey("other", 0)
	c.put(changed, []byte{1}, mark{}, time.Time{})
	c.put(other, []byte{1}, mark{}, time.Time{})
	c.altered("items")
	assert.Nil(t, c.get(changed))
	assert.NotNil(t, c.get(other))
	assert.Equal(t, 1+entryBytes, c.size)
}
