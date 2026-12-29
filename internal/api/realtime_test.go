package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

type fakeHub struct {
	err     error
	served  int
	session realtime.Session
}

func (h *fakeHub) Serve(_ http.ResponseWriter, _ *http.Request, session realtime.Session) error {
	h.served++
	h.session = session
	return h.err
}

func (h *fakeHub) Connections() int { return h.served }

func Test_server_follow(t *testing.T) {
	signedIn := auth.Caller{Kind: auth.SignedIn, ID: "u1", Roles: []string{"reader"}}
	cases := []struct {
		name       string
		method     string
		target     string
		origin     string
		caller     auth.Caller
		hubErr     error
		wantStatus int
		wantCode   string
		wantAsked  int
		wantServed int
		wantWho    rules.Who
		wantCheck  bool
	}{
		{name: "visitor parameter does not ask the sign-in", target: "/ws?as=visitor", caller: signedIn, wantStatus: http.StatusOK, wantServed: 1},
		{name: "signed in: the hub gets who and a check", target: "/ws", caller: signedIn, wantStatus: http.StatusOK, wantAsked: 1, wantServed: 1, wantWho: rules.Who{ID: "u1", Roles: []string{"reader"}}, wantCheck: true},
		{name: "signed out: the hub gets a visitor", target: "/ws", caller: auth.Caller{Kind: auth.Visitor}, wantStatus: http.StatusOK, wantAsked: 1, wantServed: 1},
		{name: "unavailable provider answers before any upgrade", target: "/ws", caller: auth.Caller{Kind: auth.Unavailable}, wantStatus: http.StatusServiceUnavailable, wantCode: codeUnavailable, wantAsked: 1},
		{name: "as=user is refused", target: "/ws?as=user", caller: signedIn, wantStatus: http.StatusBadRequest, wantCode: codeInvalid},
		{name: "another parameter is refused", target: "/ws?page=2", caller: signedIn, wantStatus: http.StatusBadRequest, wantCode: codeInvalid},
		{name: "repeated as=visitor is refused", target: "/ws?as=visitor&as=visitor", caller: signedIn, wantStatus: http.StatusBadRequest, wantCode: codeInvalid},
		{name: "cross-site origin is refused, the sign-in not asked", target: "/ws", origin: "http://other.example", caller: signedIn, wantStatus: http.StatusForbidden, wantCode: codeOriginRefused},
		{name: "same origin is accepted", target: "/ws", origin: "http://localhost", caller: signedIn, wantStatus: http.StatusOK, wantAsked: 1, wantServed: 1, wantWho: rules.Who{ID: "u1", Roles: []string{"reader"}}, wantCheck: true},
		{name: "POST is not allowed", method: http.MethodPost, target: "/ws", caller: signedIn, wantStatus: http.StatusMethodNotAllowed},
		{name: "stopping hub answers unavailable", target: "/ws", caller: signedIn, hubErr: realtime.ErrStopped, wantStatus: http.StatusServiceUnavailable, wantAsked: 1, wantServed: 1, wantWho: rules.Who{ID: "u1", Roles: []string{"reader"}}, wantCheck: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			method := http.MethodGet
			if c.method != "" {
				method = c.method
			}
			hub := &fakeHub{err: c.hubErr}
			signIn := &fakeSignIn{caller: c.caller}
			handler, _ := setupAPI(t, Config{SignIn: signIn, Hub: hub})
			headers := map[string]string{}
			if c.origin != "" {
				headers["Origin"] = c.origin
			}

			rec := serve(handler, setupRequest(t, method, c.target, "", headers))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantCode != "" {
				var problem struct {
					Code string `json:"code"`
				}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))
				assert.Equal(t, c.wantCode, problem.Code)
			}
			assert.Equal(t, c.wantAsked, signIn.asked)
			assert.Equal(t, c.wantServed, hub.served)
			assert.Equal(t, c.wantWho, hub.session.Who)
			assert.Equal(t, c.wantCheck, hub.session.Check != nil)
		})
	}
}

func Test_server_follow_plainGet(t *testing.T) {
	hub := realtime.New(func() *schema.Schema { return &schema.Schema{} }, nil)
	handler, _ := setupAPI(t, Config{Hub: hub})

	rec := serve(handler, setupRequest(t, http.MethodGet, "/ws", "", nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(t, `{"code":"invalid"}`, rec.Body.String())
	assert.Empty(t, rec.Header().Get("Upgrade"))
}

func Test_server_follow_cookie(t *testing.T) {
	hub := realtime.New(func() *schema.Schema { return &schema.Schema{} }, nil)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hub.Close(ctx)
	})
	handler, _ := setupAPI(t, Config{Hub: hub})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	conn, resp, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.CloseNow() })

	assert.Equal(t, http.StatusSwitchingProtocols, resp.StatusCode)
	assert.Contains(t, resp.Header.Values("Set-Cookie"), "sid=1")
}
