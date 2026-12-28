package realtime

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/rules"
)

func Test_Hub_read(t *testing.T) {
	cases := []struct {
		name       string
		size       int
		wantClosed bool
	}{
		{name: "a message of 64 KiB is read", size: maxMessageBytes},
		{name: "a message over 64 KiB closes the connection with 1009", size: maxMessageBytes + 1, wantClosed: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			conn := setupDial(t, setupServer(t, hub, Session{Who: reader}))

			sendMessage(t, conn, strings.Repeat("x", c.size))
			if c.wantClosed {
				assert.Equal(t, websocket.StatusMessageTooBig, expectClose(t, conn).Code)
				return
			}
			expectMessage(t, conn, `{"type":"refused","code":"invalid"}`)
		})
	}
}

func Test_Hub_ping(t *testing.T) {
	cases := []struct {
		name  string
		reads bool
	}{
		{name: "a client that never reads is closed"},
		{name: "a client that reads stays open", reads: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			hub.pingEvery = 10 * time.Millisecond
			hub.ioTimeout = 200 * time.Millisecond
			conn := setupDial(t, setupServer(t, hub, Session{Who: admin}))

			if !c.reads {
				assert.Eventually(t, func() bool { return connectionCount(hub) == 0 }, waitFor, time.Millisecond)
				ctx, cancel := context.WithTimeout(t.Context(), waitFor)
				defer cancel()
				_, _, err := conn.Read(ctx)
				assert.Error(t, err)
				return
			}
			go func() {
				for {
					if _, _, err := conn.Read(t.Context()); err != nil {
						return
					}
				}
			}()
			time.Sleep(20 * hub.pingEvery)
			assert.Equal(t, 1, connectionCount(hub))
		})
	}
}

func connectionCount(hub *Hub) int {
	hub.mu.RLock()
	defer hub.mu.RUnlock()
	return len(hub.connections)
}

func Test_Hub_watch(t *testing.T) {
	held := rules.Who{ID: "u1", Roles: []string{"x", "y"}}
	cases := []struct {
		name      string
		answer    rules.Who
		err       error
		visitor   bool
		wantClose bool
	}{
		{name: "another role set closes with session", answer: rules.Who{ID: "u1", Roles: []string{"x"}}, wantClose: true},
		{name: "another ID closes with session", answer: rules.Who{ID: "u2", Roles: []string{"x", "y"}}, wantClose: true},
		{name: "a failing check closes with session", err: errors.New("provider down"), wantClose: true},
		{name: "the same roles in another order stay open", answer: rules.Who{ID: "u1", Roles: []string{"y", "x"}}},
		{name: "a visitor is never checked", visitor: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			hub.checkEvery = time.Millisecond
			checked := make(chan struct{}, 1)
			session := Session{Who: held, Check: func(context.Context) (rules.Who, error) {
				select {
				case checked <- struct{}{}:
				default:
				}
				return c.answer, c.err
			}}
			if c.visitor {
				session = Session{}
			}
			conn := setupDial(t, setupServer(t, hub, session))

			if c.wantClose {
				closed := expectClose(t, conn)
				assert.Equal(t, websocket.StatusPolicyViolation, closed.Code)
				assert.Equal(t, "session", closed.Reason)
				return
			}
			if !c.visitor {
				select {
				case <-checked:
				case <-time.After(waitFor):
					t.Fatal("the session was never checked")
				}
			}
			sendMessage(t, conn, setupSubscribe("a"))
			expectMessage(t, conn, `{"type":"subscribed"}`)
			hub.Written(map[string]bool{"a": true})
			expectMessage(t, conn, `{"type":"changed","table":"a"}`)
		})
	}
}
