package realtime

import (
	"encoding/json"
	"testing"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
)

func followed(c *connection, tables ...string) {
	s := setupSchema()
	c.follow(s, fixed(s), subscription{tables: tables})
}

func followedChannels(c *connection, channels ...string) {
	s := setupSchema()
	c.follow(s, fixed(s), subscription{channels: channels})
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

			assert.Equal(t, c.want, conn.follow(judged, fixed(current), subscription{tables: []string{"a"}}))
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

func Test_connection_publish(t *testing.T) {
	cases := []struct {
		name  string
		steps func(*connection)
		want  []message
	}{
		{name: "message of a followed channel is queued", steps: func(c *connection) {
			followedChannels(c, "news")
			c.publish(message{Type: typeMessage, Channel: "news", Data: json.RawMessage("1")})
		}, want: []message{{Type: typeSubscribed}, {Type: typeMessage, Channel: "news", Data: json.RawMessage("1")}}},
		{name: "message of a channel not followed is dropped", steps: func(c *connection) {
			followedChannels(c, "news")
			c.publish(message{Type: typeMessage, Channel: "team", Data: json.RawMessage("1")})
		}, want: []message{{Type: typeSubscribed}}},
		{name: "message before any subscription is dropped", steps: func(c *connection) {
			c.publish(message{Type: typeMessage, Channel: "news", Data: json.RawMessage("1")})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := newConnection(nil, reader)
			c.steps(conn)

			assert.Equal(t, c.want, conn.take())
		})
	}
}

func Test_connection_queue(t *testing.T) {
	cases := []struct {
		name  string
		steps func(*connection)
		want  []message
	}{
		{name: "a new subscription drops the messages of a channel left out, keeps the others and the replies", steps: func(c *connection) {
			followedChannels(c, "news", "team")
			c.publish(message{Type: typeMessage, Channel: "news", Data: json.RawMessage("1")})
			c.publish(message{Type: typeMessage, Channel: "team", Data: json.RawMessage("2")})
			followedChannels(c, "news")
			c.publish(message{Type: typeMessage, Channel: "news", Data: json.RawMessage("3")})
		}, want: []message{
			{Type: typeSubscribed},
			{Type: typeMessage, Channel: "news", Data: json.RawMessage("1")},
			{Type: typeSubscribed},
			{Type: typeMessage, Channel: "news", Data: json.RawMessage("3")},
		}},
		{name: "a refusal drops all the messages and keeps the replies", steps: func(c *connection) {
			followedChannels(c, "news")
			c.publish(message{Type: typeMessage, Channel: "news", Data: json.RawMessage("1")})
			c.refuse(message{Type: typeRefused, Code: codeInvalid})
		}, want: []message{{Type: typeSubscribed}, {Type: typeRefused, Code: codeInvalid}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := newConnection(nil, reader)
			c.steps(conn)

			assert.Equal(t, c.want, conn.take())
		})
	}
}

func Test_connection_queueLocked(t *testing.T) {
	cases := []struct {
		name       string
		count      int
		wantClosed bool
	}{
		{name: "64 unread replies and messages are kept", count: maxQueued},
		{name: "a 65th unread one closes the connection", count: maxQueued + 1, wantClosed: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := newConnection(nil, reader)
			conn.mu.Lock()
			for i := range c.count {
				next := message{Type: typeSubscribed}
				if i%2 == 1 {
					next = message{Type: typeMessage, Channel: "news"}
				}
				conn.queueLocked(next)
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
