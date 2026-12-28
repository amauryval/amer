package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func Test_Hub_Send(t *testing.T) {
	cases := []struct {
		name string
		data []any
		want []string
	}{
		{name: "object", data: []any{map[string]int{"a": 1}}, want: []string{`{"type":"message","channel":"news","data":{"a":1}}`}},
		{name: "nil is sent as null", data: []any{nil}, want: []string{`{"type":"message","channel":"news","data":null}`}},
		{name: "zero is sent", data: []any{0}, want: []string{`{"type":"message","channel":"news","data":0}`}},
		{name: "several arrive in order", data: []any{1, "b", 3}, want: []string{
			`{"type":"message","channel":"news","data":1}`,
			`{"type":"message","channel":"news","data":"b"}`,
			`{"type":"message","channel":"news","data":3}`,
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			conn := setupDial(t, setupServer(t, hub, Session{Who: rules.Who{}}))
			sendMessage(t, conn, setupSubscribeChannels("news"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			for _, data := range c.data {
				require.NoError(t, hub.Send("news", data))
			}
			for _, want := range c.want {
				expectMessage(t, conn, want)
			}
		})
	}
}

func Test_Hub_Send_follow(t *testing.T) {
	cases := []struct {
		name       string
		who        rules.Who
		subscribed string
		sent       string
	}{
		{name: "visitor receives nothing of a channel of roles", subscribed: "news", sent: "team"},
		{name: "reader receives nothing of the administrator's channel", who: reader, subscribed: "team", sent: "admins"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who}))
			sendMessage(t, conn, setupSubscribeChannels(c.subscribed))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			require.NoError(t, hub.Send(c.sent, "lost"))
			require.NoError(t, hub.Send(c.subscribed, "kept"))
			expectMessage(t, conn, `{"type":"message","channel":"`+c.subscribed+`","data":"kept"}`)
		})
	}
}

func Test_Hub_Send_before(t *testing.T) {
	hub := setupHub(t, fixed(setupSchema()))
	require.NoError(t, hub.Send("news", "before"))

	conn := setupDial(t, setupServer(t, hub, Session{Who: rules.Who{}}))
	sendMessage(t, conn, setupSubscribeChannels("news"))
	expectMessage(t, conn, `{"type":"subscribed"}`)
	require.NoError(t, hub.Send("news", "after"))
	expectMessage(t, conn, `{"type":"message","channel":"news","data":"after"}`)
}

func Test_Hub_Send_error(t *testing.T) {
	cases := []struct {
		name    string
		channel string
		data    any
		wantErr bool
	}{
		{name: "undeclared channel", channel: "x", data: 1, wantErr: true},
		{name: "undeclared channel with nil data", channel: "x", wantErr: true},
		{name: "data not encoded in JSON, nobody follows", channel: "news", data: func() {}, wantErr: true},
		{name: "nil data, nobody follows", channel: "news"},
		{name: "data encoded, nobody follows", channel: "news", data: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))

			err := hub.Send(c.channel, c.data)
			if c.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func Test_Hub_concurrent(t *testing.T) {
	hub := setupHub(t, fixed(setupSchema()))
	server := setupServer(t, hub, Session{Who: admin})
	subscription := `{"type":"subscribe","tables":["a","b"],"channels":["news"]}`
	var clients, readers, senders sync.WaitGroup
	for range 3 {
		conn := setupDial(t, server)
		readers.Go(func() {
			for {
				if _, _, err := conn.Read(t.Context()); err != nil {
					return
				}
			}
		})
		clients.Go(func() {
			for range 10 {
				_ = conn.Write(t.Context(), websocket.MessageText, []byte(subscription))
			}
		})
	}
	senders.Go(func() {
		for i := range 20 {
			assert.NoError(t, hub.Send("news", i))
		}
	})
	senders.Go(func() {
		for range 10 {
			hub.Written(map[string]bool{"a": true})
			hub.Changed([]string{"b"})
		}
	})

	ctx, cancel := context.WithTimeout(t.Context(), waitFor)
	defer cancel()
	hub.Close(ctx)
	clients.Wait()
	senders.Wait()
	readers.Wait()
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
