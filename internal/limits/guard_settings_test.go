package limits

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Guard_SpecializedRatesChange(t *testing.T) {
	cases := []struct {
		name      string
		configure func(*Config, func() int)
		ask       func(*Guard, string) (time.Duration, bool)
		initial   int
		raised    int
	}{
		{name: "tiles", configure: func(c *Config, rate func() int) { c.TileRate = rate }, ask: (*Guard).Tile, initial: 1200, raised: 2400},
		{name: "exports", configure: func(c *Config, rate func() int) { c.ExportRate = rate }, ask: (*Guard).Export, initial: 10, raised: 20},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clock := setupClock()
			rate := c.initial
			config := Config{Now: clock.Now, Rate: func() int { return 0 }}
			c.configure(&config, func() int { return rate })
			guard := NewGuard(config)
			for range c.initial {
				_, ok := c.ask(guard, "shared")
				require.True(t, ok)
			}
			wait, ok := c.ask(guard, "shared")
			require.False(t, ok)
			assert.Equal(t, time.Minute/time.Duration(c.initial), wait)
			_, ok = guard.Request("shared")
			assert.True(t, ok)

			rate = c.raised
			clock.now = clock.now.Add(wait/2 + time.Nanosecond)
			_, ok = c.ask(guard, "shared")
			assert.True(t, ok)
		})
	}
}

func Test_Guard_ConcurrentLimitsChange(t *testing.T) {
	cases := []struct {
		name      string
		configure func(*Config, func() int)
		hold      func(*Guard, string) (func(), bool)
		limit     int
	}{
		{name: "exports", configure: func(c *Config, limit func() int) { c.ExportConcurrent = limit }, hold: (*Guard).Receiving, limit: 1},
		{name: "live connections", configure: func(c *Config, limit func() int) { c.SocketConcurrent = limit }, hold: (*Guard).Socket, limit: 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			limit := c.limit + 1
			config := Config{}
			c.configure(&config, func() int { return limit })
			guard := NewGuard(config)
			var held []func()
			for range limit {
				release, ok := c.hold(guard, "shared")
				require.True(t, ok)
				held = append(held, release)
			}

			limit = c.limit
			_, ok := c.hold(guard, "shared")
			require.False(t, ok)
			held[0]()
			_, ok = c.hold(guard, "shared")
			require.False(t, ok)
			held[1]()
			release, ok := c.hold(guard, "shared")
			require.True(t, ok)
			release()
			for _, release := range held[2:] {
				release()
			}
		})
	}
}
