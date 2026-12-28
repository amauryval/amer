package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const waitFor = 5 * time.Second

var (
	admin  = rules.Who{Administrator: true}
	reader = rules.Who{ID: "u1", Roles: []string{"reader"}}
)

func setupSchema() *schema.Schema {
	return &schema.Schema{Tables: map[string]*schema.Table{
		"a": {Name: "a", API: true, Public: &schema.Public{}, Realtime: true, Roles: map[string]schema.Right{"reader": schema.RightRead}},
		"b": {Name: "b", API: true, Public: &schema.Public{}, Realtime: true},
		"c": {Name: "c", API: true, Public: &schema.Public{}},
	}}
}

func fixed(s *schema.Schema) func() *schema.Schema {
	return func() *schema.Schema { return s }
}

func setupChannels() map[string]Channel {
	return map[string]Channel{
		"news":   {Public: true},
		"team":   {Roles: []string{"reader"}},
		"admins": {},
	}
}

func setupHub(t *testing.T, current func() *schema.Schema) *Hub {
	t.Helper()
	hub := New(current, setupChannels())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), waitFor)
		defer cancel()
		hub.Close(ctx)
	})
	return hub
}

func setupServer(t *testing.T, hub *Hub, session Session) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = hub.Serve(w, r, session)
	}))
	t.Cleanup(server.Close)
	return server
}

func setupDial(t *testing.T, server *httptest.Server) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitFor)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

func setupSubscribe(tables ...string) string {
	content, _ := json.Marshal(map[string]any{"type": "subscribe", "tables": tables})
	return string(content)
}

func setupSubscribeChannels(channels ...string) string {
	content, _ := json.Marshal(map[string]any{"type": "subscribe", "channels": channels})
	return string(content)
}

func sendMessage(t *testing.T, conn *websocket.Conn, message string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitFor)
	defer cancel()
	require.NoError(t, conn.Write(ctx, websocket.MessageText, []byte(message)))
}

func expectMessage(t *testing.T, conn *websocket.Conn, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitFor)
	defer cancel()
	_, data, err := conn.Read(ctx)
	require.NoError(t, err)
	require.JSONEq(t, want, string(data))
}

func expectClose(t *testing.T, conn *websocket.Conn) websocket.CloseError {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitFor)
	defer cancel()
	for {
		_, _, err := conn.Read(ctx)
		if err == nil {
			continue
		}
		var closed websocket.CloseError
		require.ErrorAs(t, err, &closed)
		return closed
	}
}
