package limits

import (
	"log/slog"
	"net/http"
	"sync"
	"time"
)

const (
	// socketsPerKey is the connections of /ws one address may hold at once.
	socketsPerKey = 100
	// tileRate is the tiles and their descriptions one address may ask a minute.
	tileRate = 1200
	// exportRate is the exports one address may ask a minute.
	exportRate = 10
)

// Config is what a guard is built from.
type Config struct {
	Proxies Proxies
	// Rate is the requests a minute of one address, read at each request; nil or 0 for no limit.
	Rate   func() int
	Logger *slog.Logger
	Now    func() time.Time // nil for time.Now
}

// Guard tells the visitor of a request and counts what each asks.
type Guard struct {
	proxies  Proxies
	logger   *slog.Logger
	requests *limiter
	tiles    *limiter
	exports  *limiter
	warned   sync.Once

	mu      sync.Mutex
	sockets map[string]int
}

// NewGuard creates the guard of one instance.
func NewGuard(config Config) *Guard {
	if config.Rate == nil {
		config.Rate = func() int { return 0 }
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.Logger == nil {
		config.Logger = slog.Default()
	}
	return &Guard{proxies: config.Proxies, logger: config.Logger,
		requests: newLimiter(config.Rate, config.Now),
		tiles:    newLimiter(func() int { return tileRate }, config.Now),
		exports:  newLimiter(func() int { return exportRate }, config.Now), sockets: map[string]int{}}
}

// Visitor is the key the request counts under: the address of who sends it, behind the proxies.
func (g *Guard) Visitor(r *http.Request) string {
	address, undeclared, ok := g.proxies.visitor(r)
	if undeclared {
		g.warned.Do(func() {
			g.logger.Warn("TRUSTED_PROXY is not set for the proxy sending X-Forwarded-For: all visitors share one limit",
				"proxy", address.String())
		})
	}
	if !ok {
		return r.RemoteAddr
	}
	return keyOf(address)
}

// Request counts one request of the key, or tells how long until the next is taken.
func (g *Guard) Request(key string) (wait time.Duration, ok bool) {
	return g.requests.take(key)
}

// Tile counts one request of the tiles of the key, apart from the others.
func (g *Guard) Tile(key string) (wait time.Duration, ok bool) {
	return g.tiles.take(key)
}

// Export counts one export of the key, apart from the others.
func (g *Guard) Export(key string) (wait time.Duration, ok bool) {
	return g.exports.take(key)
}

// Exportable tells whether an export of the key would be taken, without counting one.
func (g *Guard) Exportable(key string) (wait time.Duration, ok bool) {
	return g.exports.peek(key)
}

// Socket holds one of the connections of the key until release is called.
func (g *Guard) Socket(key string) (release func(), ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.sockets[key] >= socketsPerKey {
		return nil, false
	}
	g.sockets[key]++
	return func() { g.release(key) }, true
}

func (g *Guard) release(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.sockets[key]--; g.sockets[key] <= 0 {
		delete(g.sockets, key)
	}
}
