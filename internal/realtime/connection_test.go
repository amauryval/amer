package realtime

import (
	"testing"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
)

func followed(c *connection, tables ...string) {
	s := setupSchema()
	c.follow(s, fixed(s), tables)
}

func Test_connection_follow(t *testing.T) {
	cases := []struct {
		name    string
		changed bool
		want    bool
	}{
		{name: "schema in place: the tables are followed", want: true},
		{name: "schema changed since judged: nothing is followed", changed: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			judged := setupSchema()
			current := judged
			if c.changed {
				current = setupSchema()
			}
			conn := newConnection(nil, reader)

			assert.Equal(t, c.want, conn.follow(judged, fixed(current), []string{"a"}))
			if c.want {
				assert.Equal(t, []message{{Type: typeSubscribed}}, conn.take())
			} else {
				assert.Empty(t, conn.take())
			}
		})
	}
}

func Test_connection_take(t *testing.T) {
	cases := []struct {
		name  string
		steps func(*connection)
		want  []message
	}{
		{name: "several signals of one table are one", steps: func(c *connection) {
			followed(c, "a")
			_ = c.take()
			for range 3 {
				c.changed([]string{"a"})
			}
		}, want: []message{{Type: typeChanged, Table: "a"}}},
		{name: "replies come before the signals, tables in order", steps: func(c *connection) {
			followed(c, "a", "b")
			c.changed([]string{"b", "a"})
		}, want: []message{{Type: typeSubscribed}, {Type: typeChanged, Table: "a"}, {Type: typeChanged, Table: "b"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := newConnection(nil, reader)
			c.steps(conn)

			assert.Equal(t, c.want, conn.take())
		})
	}
}

func Test_connection_replyLocked(t *testing.T) {
	cases := []struct {
		name       string
		count      int
		wantClosed bool
	}{
		{name: "64 unread replies are kept", count: maxReplies},
		{name: "a 65th unread reply closes the connection", count: maxReplies + 1, wantClosed: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := newConnection(nil, reader)
			conn.mu.Lock()
			for range c.count {
				conn.replyLocked(message{Type: typeSubscribed})
			}
			conn.mu.Unlock()

			code, reason := conn.closing()
			if c.wantClosed {
				assert.Equal(t, websocket.StatusPolicyViolation, code)
				assert.Equal(t, "slow", reason)
			} else {
				assert.Zero(t, code)
			}
			assert.Equal(t, c.wantClosed, conn.life.Err() != nil)
		})
	}
}
