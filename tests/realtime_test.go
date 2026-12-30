package amer_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func Test_App_Realtime(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupAdmin(t, base)
	other := setupAdmin(t, base)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket := setupSocket(t, base, admin)
	sendSocket(t, socket, `{"type":"subscribe","tables":["items"]}`)
	expectSocket(t, socket, `{"type":"subscribed"}`)

	status, _ := call(t, other, http.MethodPost, base+"/api/table/items", "", `{"title":"b"}`)
	require.Equal(t, http.StatusCreated, status)
	expectSocket(t, socket, `{"type":"changed","table":"items"}`)

	closed := make(chan error, 1)
	go func() {
		_, _, err := socket.Read(ctx)
		closed <- err
	}()
	started := time.Now()
	require.NoError(t, stop())
	assert.Less(t, time.Since(started), 5*time.Second)
	select {
	case err := <-closed:
		assert.Equal(t, websocket.StatusGoingAway, websocket.CloseStatus(err))
	case <-time.After(5 * time.Second):
		t.Fatal("the client was not told the instance stops")
	}
}

func Test_App_RealtimeChannel(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	app.Channel(amer.Channel{Name: "news", Public: true})
	app.Function("notify", func(http.ResponseWriter, *http.Request) error {
		return app.Send("news", map[string]int{"a": 1})
	})
	base, stop := startApp(t, app, logs)
	visitor := setupSocket(t, base, nil)
	sendSocket(t, visitor, `{"type":"subscribe","channels":["news"]}`)
	expectSocket(t, visitor, `{"type":"subscribed"}`)

	status, _ := call(t, setupAdmin(t, base), http.MethodPost, base+"/api/rpc/notify", "", "")
	require.Equal(t, http.StatusOK, status)
	expectSocket(t, visitor, `{"type":"message","channel":"news","data":{"a":1}}`)
	require.NoError(t, stop())
}

func setupSocket(t *testing.T, base string, client *http.Client) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(base, "http")+"/ws", &websocket.DialOptions{HTTPClient: client})
	require.NoError(t, err)
	t.Cleanup(func() { _ = socket.CloseNow() })
	return socket
}

func sendSocket(t *testing.T, socket *websocket.Conn, message string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, socket.Write(ctx, websocket.MessageText, []byte(message)))
}

func expectSocket(t *testing.T, socket *websocket.Conn, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, data, err := socket.Read(ctx)
	require.NoError(t, err)
	assert.JSONEq(t, want, string(data))
}
