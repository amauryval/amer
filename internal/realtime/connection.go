package realtime

import (
	"context"
	"maps"
	"slices"
	"sync"

	"github.com/coder/websocket"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const maxReplies = 64

// connection is one client: who it is, what it follows and what waits to be written to it.
type connection struct {
	socket *websocket.Conn
	who    rules.Who
	// ctx bounds the reads and the writes of the socket: abort drops it without a closing handshake.
	ctx   context.Context
	abort context.CancelFunc
	// life is done once the connection has to be closed, with code and reason.
	life context.Context
	quit context.CancelFunc
	wake chan struct{}

	mu        sync.Mutex
	following map[string]bool
	waiting   map[string]bool // the tables to signal, several signals of one being one
	replies   []message
	code      websocket.StatusCode
	reason    string
}

func newConnection(socket *websocket.Conn, who rules.Who) *connection {
	ctx, abort := context.WithCancel(context.Background())
	life, quit := context.WithCancel(ctx)
	return &connection{socket: socket, who: who, ctx: ctx, abort: abort, life: life, quit: quit,
		wake: make(chan struct{}, 1), waiting: map[string]bool{}}
}

// end asks for the connection to be closed; the first to ask gives the code.
func (c *connection) end(code websocket.StatusCode, reason string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.endLocked(code, reason)
}

func (c *connection) endLocked(code websocket.StatusCode, reason string) {
	if c.code == 0 {
		c.code, c.reason = code, reason
		c.quit()
	}
}

// closing returns what the connection is closed with, once life is done.
func (c *connection) closing() (websocket.StatusCode, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.code, c.reason
}

// replyLocked queues a reply, and closes a client that lets them pile up.
func (c *connection) replyLocked(reply message) {
	if len(c.replies) >= maxReplies {
		c.endLocked(websocket.StatusPolicyViolation, "slow")
		return
	}
	c.replies = append(c.replies, reply)
	c.signalWriter()
}

// follow replaces what is followed and says so, unless the schema is no longer the one the tables
// were judged under. Holding the mutex, no signal falls between the check and the registration.
func (c *connection) follow(judged *schema.Schema, current func() *schema.Schema, tables []string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if current() != judged {
		return false
	}
	c.following = make(map[string]bool, len(tables))
	for _, table := range tables {
		c.following[table] = true
	}
	maps.DeleteFunc(c.waiting, func(table string, _ bool) bool { return !c.following[table] })
	c.replyLocked(message{Type: typeSubscribed})
	return true
}

// refuse leaves nothing followed and tells why.
func (c *connection) refuse(reply message) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.following = nil
	clear(c.waiting)
	c.replyLocked(reply)
}

func (c *connection) written(current *schema.Schema, tables map[string]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for table, visitorSees := range tables {
		if !c.following[table] {
			continue
		}
		if may, whole := rules.Follows(current, table, c.who); may && (whole || visitorSees) {
			c.markLocked(table)
		}
	}
}

func (c *connection) changed(tables []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, table := range tables {
		if c.following[table] {
			c.markLocked(table)
		}
	}
}

func (c *connection) markLocked(table string) {
	c.waiting[table] = true
	c.signalWriter()
}

func (c *connection) signalWriter() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// take empties what waits: the replies first, so that subscribed precedes the signals after it.
func (c *connection) take() []message {
	c.mu.Lock()
	defer c.mu.Unlock()
	messages := c.replies
	c.replies = nil
	for _, table := range slices.Sorted(maps.Keys(c.waiting)) {
		messages = append(messages, message{Type: typeChanged, Table: table})
	}
	clear(c.waiting)
	return messages
}
