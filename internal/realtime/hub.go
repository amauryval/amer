// Package realtime keeps the WebSocket connections of an instance, signals them the tables that
// changed and sends them the messages of the project.
package realtime

import (
	"context"
	"encoding/json"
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
	Who rules.Who
	// API is the named API the connection is made to, "" the main one.
	API string
	// Version is the version of that API whose names the connection goes by, "" its current one.
	Version string
	Check   func(context.Context) (rules.Who, error)
}

// Channel is who may follow the messages of one channel, besides the administrator.
type Channel struct {
	Public bool
	Roles  []string
}

// OpenTo reports whether who may follow the channel.
func (c Channel) OpenTo(who rules.Who) bool {
	access := schema.FunctionAccess{Public: c.Public, Roles: c.Roles}
	return who.Administrator || access.Allows(who.SignedIn(), who.Roles)
}

// Hub keeps the connections and tells each what it follows. It never waits for a client.
type Hub struct {
	current    func() *schema.Schema
	channels   map[string]Channel
	checkEvery time.Duration
	pingEvery  time.Duration
	ioTimeout  time.Duration

	// mu is taken before the mutex of a connection, never after.
	mu          sync.RWMutex
	connections map[*connection]struct{}
	stopped     bool
	serving     sync.WaitGroup
}

// New creates a hub judging rights by the schema current returns, which is a new value after a change,
// and by the channels, by name, which no longer change.
func New(current func() *schema.Schema, channels map[string]Channel) *Hub {
	return &Hub{current: current, channels: channels, checkEvery: checkEvery, pingEvery: pingEvery,
		ioTimeout: ioTimeout, connections: map[*connection]struct{}{}}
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
	c.api, c.version = session.API, session.Version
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

// Changed signals the tables a change of the schema touched to all who follow them; none touched is
// a change of the versions of the API.
func (h *Hub) Changed(tables []string) {
	current := h.current()
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.connections {
		if c.ofTables() {
			c.changed(tables)
		} else {
			c.revised(current, tables)
		}
	}
}

// Send queues data, encoded in JSON, for the connections following the channel.
func (h *Hub) Send(channel string, data any) error {
	if _, declared := h.channels[channel]; !declared {
		return fmt.Errorf("send on channel %q: not declared", channel)
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("send on channel %q: encode: %w", channel, err)
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.connections {
		c.publish(message{Type: typeMessage, Channel: channel, Data: encoded})
	}
	return nil
}

// Connections is how many connections are open.
func (h *Hub) Connections() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.connections)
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
	if !c.ofTables() {
		c.revised(h.current(), nil)
	}
	if h.stopped {
		c.end(websocket.StatusGoingAway, "")
	}
}

func (h *Hub) remove(c *connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.connections, c)
}
