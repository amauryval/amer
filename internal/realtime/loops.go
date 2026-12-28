package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/amauryval/amer/internal/rules"
)

const maxMessageBytes = 64 << 10

// run reads the connection on the caller's goroutine, beside one writing it and one watching it,
// and returns once all three are done.
func (h *Hub) run(c *connection, check func(context.Context) (rules.Who, error)) {
	defer c.abort()
	var loops sync.WaitGroup
	loops.Go(func() { h.write(c) })
	loops.Go(func() { h.watch(c, check) })
	h.read(c)
	c.end(websocket.StatusNormalClosure, "")
	loops.Wait()
}

// read ends when the socket does: the client left, broke the protocol, or it was closed.
func (h *Hub) read(c *connection) {
	c.socket.SetReadLimit(maxMessageBytes)
	for {
		_, data, err := c.socket.Read(c.ctx)
		if err != nil {
			return
		}
		h.subscribe(c, data)
	}
}

// write ends once the connection has to be closed, which it then does, or a write fails.
func (h *Hub) write(c *connection) {
	for {
		select {
		case <-c.life.Done():
			code, reason := c.closing()
			// The client may be gone already: there is nobody to tell of a failed goodbye.
			_ = c.socket.Close(code, reason)
			return
		case <-c.wake:
		}
		for _, next := range c.take() {
			if c.life.Err() != nil {
				break
			}
			if err := h.send(c, next); err != nil {
				c.end(websocket.StatusPolicyViolation, "slow")
				_ = c.socket.CloseNow()
				return
			}
		}
	}
}

func (h *Hub) send(c *connection, next message) error {
	content, err := json.Marshal(next)
	if err != nil {
		return fmt.Errorf("encode a message: %w", err)
	}
	ctx, cancel := context.WithTimeout(c.ctx, h.ioTimeout)
	defer cancel()
	return c.socket.Write(ctx, websocket.MessageText, content)
}

// watch pings the peer and checks its session again, until the connection ends.
func (h *Hub) watch(c *connection, check func(context.Context) (rules.Who, error)) {
	pings := time.NewTicker(h.pingEvery)
	defer pings.Stop()
	var checks <-chan time.Time
	if check != nil {
		ticker := time.NewTicker(h.checkEvery)
		defer ticker.Stop()
		checks = ticker.C
	}
	for {
		select {
		case <-c.life.Done():
			return
		case <-pings.C:
			h.ping(c)
		case <-checks:
			h.checkSession(c, check)
		}
	}
}

func (h *Hub) ping(c *connection) {
	ctx, cancel := context.WithTimeout(c.ctx, h.ioTimeout)
	defer cancel()
	if err := c.socket.Ping(ctx); err != nil && c.life.Err() == nil {
		c.end(websocket.StatusPolicyViolation, "ping")
		c.abort()
	}
}

func (h *Hub) checkSession(c *connection, check func(context.Context) (rules.Who, error)) {
	ctx, cancel := context.WithTimeout(c.life, h.ioTimeout)
	defer cancel()
	if now, err := check(ctx); err != nil || !sameCaller(c.who, now) {
		c.end(websocket.StatusPolicyViolation, "session")
	}
}

func sameCaller(a, b rules.Who) bool {
	set := func(roles []string) []string { return slices.Compact(slices.Sorted(slices.Values(roles))) }
	return a.ID == b.ID && a.Administrator == b.Administrator && slices.Equal(set(a.Roles), set(b.Roles))
}
