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

const maxQueued = 64

// connection is one client: who it is, what it follows and what waits to be written to it.
type connection struct {
	socket *websocket.Conn
	who    rules.Who
	// api and version say whose names the connection goes by, as in Session.
	api, version string
	// ctx bounds the reads and the writes of the socket: abort drops it without a closing handshake.
	ctx   context.Context
	abort context.CancelFunc
	// life is done once the connection has to be closed, with code and reason.
	life context.Context
	quit context.CancelFunc
	wake chan struct{}

	mu        sync.Mutex
	following map[string]bool // the tables, by the names of the connection
	seen      schema.VersionContent
	channels  map[string]bool
	waiting   map[string]bool // the tables to signal, several signals of one being one
	queue     []message       // the replies and messages, in order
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

// queueLocked queues a reply or a message, and closes a client that lets them pile up.
func (c *connection) queueLocked(next message) {
	if len(c.queue) >= maxQueued {
		c.endLocked(websocket.StatusPolicyViolation, "slow")
		return
	}
	c.queue = append(c.queue, next)
	c.signalWriter()
}

// follow replaces what is followed and says so, unless the schema is no longer the one the tables
// were judged under. Holding the mutex, no signal falls between the check and the registration.
func (c *connection) follow(judged *schema.Schema, current func() *schema.Schema, asked subscription) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if current() != judged {
		return false
	}
	if served, ok := judged.ServedVersion(c.api, c.version); ok {
		c.seen = served.VersionContent
	}
	c.followLocked(asked)
	c.queueLocked(message{Type: typeSubscribed})
	return true
}

// refuse leaves nothing followed and tells why.
func (c *connection) refuse(reply message) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.followLocked(subscription{})
	c.queueLocked(reply)
}

// followLocked replaces what is followed and drops what waits of the rest; the replies stay.
func (c *connection) followLocked(asked subscription) {
	c.following, c.channels = setOf(asked.tables), setOf(asked.channels)
	maps.DeleteFunc(c.waiting, func(table string, _ bool) bool { return !c.following[table] })
	c.queue = slices.DeleteFunc(c.queue, func(queued message) bool {
		return queued.Type == typeMessage && !c.channels[queued.Channel]
	})
}

func setOf(names []string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// publish queues a message of the project, if its channel is followed.
func (c *connection) publish(sent message) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.channels[sent.Channel] {
		c.queueLocked(sent)
	}
}

func (c *connection) written(current *schema.Schema, tables map[string]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for table, visitorSees := range tables {
		name, followed := c.followedAs(current, table)
		if !followed {
			continue
		}
		if may, whole := rules.Follows(current, table, c.who); may && (whole || visitorSees) {
			c.markLocked(name)
		}
	}
}

func (c *connection) changed(tables []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changedLocked(tables)
}

func (c *connection) changedLocked(tables []string) {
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

// take empties what waits: the queue first, so that subscribed precedes the signals after it.
func (c *connection) take() []message {
	c.mu.Lock()
	defer c.mu.Unlock()
	messages := c.queue
	c.queue = nil
	for _, table := range slices.Sorted(maps.Keys(c.waiting)) {
		messages = append(messages, message{Type: typeChanged, Table: table})
	}
	clear(c.waiting)
	return messages
}
