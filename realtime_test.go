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
)

func Test_App_Realtime(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupAdmin(t, base)
	other := setupAdmin(t, base)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(base, "http")+"/ws", &websocket.DialOptions{HTTPClient: admin})
	require.NoError(t, err)
	t.Cleanup(func() { _ = socket.CloseNow() })
	require.NoError(t, socket.Write(ctx, websocket.MessageText, []byte(`{"type":"subscribe","tables":["items"]}`)))
	_, data, err := socket.Read(ctx)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"subscribed"}`, string(data))

	status, _ := call(t, other, http.MethodPost, base+"/api/t/items", "", `{"title":"b"}`)
	require.Equal(t, http.StatusCreated, status)
	_, data, err = socket.Read(ctx)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"changed","table":"items"}`, string(data))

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
