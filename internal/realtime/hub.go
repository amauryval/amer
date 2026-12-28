// Package realtime keeps the WebSocket connections of an instance and signals them the tables that
// changed.
package realtime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const (
	checkEvery = 15 * time.Second
	pingEvery  = 30 * time.Second
	ioTimeout  = 10 * time.Second
)

// ErrStopped refuses a connection while the instance stops.
var ErrStopped = errors.New("the instance is stopping")

// Session is who opens a connection. Check tells who holds the session now; it is nil for a
// visitor, who is never checked.
type Session struct {
	Who   rules.Who
	Check func(context.Context) (rules.Who, error)
}

// Hub keeps the connections and tells each what it follows changed. It never waits for a client.
type Hub struct {
	current    func() *schema.Schema
	checkEvery time.Duration
	pingEvery  time.Duration
	ioTimeout  time.Duration

	// mu is taken before the mutex of a connection, never after.
	mu          sync.RWMutex
	connections map[*connection]struct{}
	stopped     bool
	serving     sync.WaitGroup
}

// New creates a hub judging rights by the schema current returns, which is a new value after a change.
func New(current func() *schema.Schema) *Hub {
	return &Hub{current: current, checkEvery: checkEvery, pingEvery: pingEvery, ioTimeout: ioTimeout,
		connections: map[*connection]struct{}{}}
}

// Serve upgrades the request, whose origin is already checked, and serves the connection until it
// ends. An upgrade refused has been answered on w.
func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, session Session) error {
	if !h.enter() {
		return ErrStopped
	}
	defer h.serving.Done()
	socket, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
		CompressionMode:    websocket.CompressionDisabled,
	})
	if err != nil {
		return fmt.Errorf("upgrade: %w", err)
	}
	c := newConnection(socket, session.Who)
	h.add(c)
	defer h.remove(c)
	h.run(c, session.Check)
	return nil
}

// Written signals the tables written to who may follow them and sees them change.
func (h *Hub) Written(tables map[string]bool) {
	current := h.current()
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.connections {
		c.written(current, tables)
	}
}

// Changed signals the tables a change of the schema touched to all who follow them.
func (h *Hub) Changed(tables []string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.connections {
		c.changed(tables)
	}
}

// Close refuses new connections, closes those open and returns once all have ended; when ctx is
// done, the connections still closing are dropped.
func (h *Hub) Close(ctx context.Context) {
	h.mu.Lock()
	h.stopped = true
	for c := range h.connections {
		c.end(websocket.StatusGoingAway, "")
	}
	h.mu.Unlock()

	ended := make(chan struct{})
	go func() {
		defer close(ended)
		h.serving.Wait()
	}()
	select {
	case <-ended:
		return
	case <-ctx.Done():
	}
	h.mu.RLock()
	for c := range h.connections {
		c.abort()
	}
	h.mu.RUnlock()
	<-ended
}

// enter counts a connection to come, so that Close waits for it.
func (h *Hub) enter() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopped {
		return false
	}
	h.serving.Add(1)
	return true
}

func (h *Hub) add(c *connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.connections[c] = struct{}{}
	if h.stopped {
		c.end(websocket.StatusGoingAway, "")
	}
}

func (h *Hub) remove(c *connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.connections, c)
}
