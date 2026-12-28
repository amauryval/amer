package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func Test_Hub_Serve(t *testing.T) {
	cases := []struct {
		name string
		who  rules.Who
	}{
		{name: "administrator follows any table", who: admin},
		{name: "user reading the table follows it", who: reader},
		{name: "visitor follows a table it may see", who: rules.Who{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who}))

			sendMessage(t, conn, setupSubscribe("a"))
			expectMessage(t, conn, `{"type":"subscribed"}`)
			hub.Written(map[string]bool{"a": true})
			expectMessage(t, conn, `{"type":"changed","table":"a"}`)
		})
	}
}

func Test_Hub_Written(t *testing.T) {
	cases := []struct {
		name        string
		who         rules.Who
		visitorSees bool
		want        bool
	}{
		{name: "administrator follows whatever the change", who: admin, want: true},
		{name: "visitor follows what it sees", visitorSees: true, want: true},
		{name: "visitor does not follow what it does not see"},
		{name: "user reading the table follows it whole", who: reader, want: true},
		{name: "user not reading the table follows what the visitor sees", who: rules.Who{ID: "u1"}, visitorSees: true, want: true},
		{name: "user not reading the table does not follow what the visitor does not see", who: rules.Who{ID: "u1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who}))

			sendMessage(t, conn, setupSubscribe("a", "b"))
			expectMessage(t, conn, `{"type":"subscribed"}`)
			hub.Written(map[string]bool{"a": c.visitorSees})
			if c.want {
				expectMessage(t, conn, `{"type":"changed","table":"a"}`)
			}
			hub.Changed([]string{"b"})
			expectMessage(t, conn, `{"type":"changed","table":"b"}`)
		})
	}
}

func Test_Hub_Changed(t *testing.T) {
	cases := []struct {
		name   string
		change func(*schema.Schema)
	}{
		{name: "right removed: no signal of a write", change: func(s *schema.Schema) { s.Tables["a"].Roles = nil }},
		{name: "realtime switched off: no signal of a write", change: func(s *schema.Schema) { s.Tables["a"].Realtime = false }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var current atomic.Pointer[schema.Schema]
			current.Store(setupSchema())
			hub := setupHub(t, current.Load)
			conn := setupDial(t, setupServer(t, hub, Session{Who: reader}))
			sendMessage(t, conn, setupSubscribe("a", "b"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			changed := setupSchema()
			c.change(changed)
			current.Store(changed)
			hub.Written(map[string]bool{"a": false})
			hub.Changed([]string{"b"})
			expectMessage(t, conn, `{"type":"changed","table":"b"}`)
			hub.Changed([]string{"a"})
			expectMessage(t, conn, `{"type":"changed","table":"a"}`)
		})
	}
}

func Test_Hub_Close(t *testing.T) {
	cases := []struct {
		name      string
		connected bool
	}{
		{name: "open connection is closed going away", connected: true},
		{name: "no connection, nothing to wait for"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			var conn *websocket.Conn
			if c.connected {
				conn = setupDial(t, setupServer(t, hub, Session{Who: admin}))
				sendMessage(t, conn, setupSubscribe("a"))
				expectMessage(t, conn, `{"type":"subscribed"}`)
			}
			ctx, cancel := context.WithTimeout(t.Context(), waitFor)
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				hub.Close(ctx)
			}()
			if c.connected {
				assert.Equal(t, websocket.StatusGoingAway, expectClose(t, conn).Code)
			}
			select {
			case <-done:
			case <-time.After(waitFor):
				t.Fatal("Close did not return once the connections ended")
			}
			err := hub.Serve(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ws", nil), Session{})
			assert.ErrorIs(t, err, ErrStopped)
		})
	}
}
