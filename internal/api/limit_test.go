package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/limits"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/store"
)

const (
	limitRate    = 60
	limitAddress = "192.0.2.1:1234"
	otherAddress = "198.51.100.7:4321"
)

type blockingHub struct{ entered chan struct{} }

func (h blockingHub) Serve(_ http.ResponseWriter, r *http.Request, _ realtime.Session) error {
	h.entered <- struct{}{}
	<-r.Context().Done()
	return nil
}

func (h blockingHub) Connections() int { return 0 }

type quietSignIn struct{ *fakeSignIn }

func (s quietSignIn) Session(http.ResponseWriter, *http.Request) (auth.Caller, func(context.Context) auth.Caller) {
	return s.caller, func(context.Context) auth.Caller { return s.caller }
}

func setupLimited(t *testing.T, now *time.Time, rate int, config Config) http.Handler {
	t.Helper()
	config.Limits = limits.NewGuard(limits.Config{Rate: func() int { return rate }, Now: func() time.Time { return *now }})
	handler, _, _ := setupFileAPI(t, config)
	return handler
}

func requestFrom(t *testing.T, method, target, address string) *http.Request {
	t.Helper()
	req := setupRequest(t, method, target, "", nil)
	req.RemoteAddr = address
	return req
}

func exhaust(t *testing.T, handler http.Handler, address string) {
	t.Helper()
	for range limitRate {
		rec := serve(handler, requestFrom(t, http.MethodGet, "/api/version", address))
		require.Equal(t, http.StatusOK, rec.Code)
	}
}

func limitedConfig(signIn SignIn) Config {
	return Config{
		SignIn:      signIn,
		Front:       setupFront(),
		Admin:       setupAdmin(),
		Pages:       map[string]PageFunc{"/notes/{id}": fixedPage(Page{Title: "Note"})},
		Functions:   map[string]Function{"rpc": {Serve: answerNothing}, "hello": {Serve: answerNothing, Address: gen.Address{Method: http.MethodGet, Path: "/hello"}}},
		Hub:         &fakeHub{},
		TileSources: &fakeTileSources{tiled: store.Tiled{SRID: 3857, Extent: setupExtent(0, nil)}},
		Tiles:       &fakeTileMaker{content: []byte(tileContent)},
		FileMaps:    setupFileMaps(nil),
		FileTurns:   fakeFileTurns{},
	}
}

func Test_server_limit(t *testing.T) {
	cases := []struct {
		name   string
		method string
		target string
	}{
		{name: "the version", method: http.MethodGet, target: "/api/version"},
		{name: "an unknown api path", method: http.MethodGet, target: "/api/x"},
		{name: "a function of the api", method: http.MethodPost, target: "/api/rpc/rpc"},
		{name: "a function with an address", method: http.MethodGet, target: "/hello"},
		{name: "a page", method: http.MethodGet, target: "/notes/12"},
		{name: "the websocket", method: http.MethodGet, target: "/ws"},
		{name: "a tile under an unknown version", method: http.MethodGet, target: "/api/v9/table/a/tiles/title/0/0/0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			signIn := &fakeSignIn{caller: callerAdmin}
			handler := setupLimited(t, &now, limitRate, limitedConfig(signIn))
			exhaust(t, handler, limitAddress)
			asked := signIn.asked

			rec := serve(handler, requestFrom(t, c.method, c.target, limitAddress))

			assert.Equal(t, http.StatusTooManyRequests, rec.Code)
			assert.JSONEq(t, `{"code":"too_many_requests"}`, rec.Body.String())
			assert.Equal(t, "1", rec.Header().Get("Retry-After"))
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			assert.Equal(t, asked, signIn.asked)
		})
	}
}

func Test_server_limit_free(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantBody   string
	}{
		{name: "a content of the api", method: http.MethodGet, target: "/api/files/a", wantStatus: http.StatusNotFound},
		{name: "a content of the api, HEAD", method: http.MethodHead, target: "/api/files/a", wantStatus: http.StatusNotFound},
		{name: "a tile of the api", method: http.MethodGet, target: "/api/table/items/tiles/a/0/0/0", wantStatus: http.StatusOK, wantBody: tileContent},
		{name: "an extent of the api", method: http.MethodGet, target: "/api/table/items/tiles/a", wantStatus: http.StatusOK},
		{name: "the admin", method: http.MethodGet, target: "/admin/", wantStatus: http.StatusOK, wantBody: "<html>admin</html>"},
		{name: "a file of the front", method: http.MethodGet, target: "/robots.txt", wantStatus: http.StatusOK, wantBody: frontRobots},
		{name: "the index of the front's router", method: http.MethodGet, target: "/other/12", wantStatus: http.StatusOK, wantBody: frontIndex},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			handler := setupLimited(t, &now, limitRate, limitedConfig(&fakeSignIn{caller: callerAdmin}))
			exhaust(t, handler, limitAddress)

			rec := serve(handler, requestFrom(t, c.method, c.target, limitAddress))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.Equal(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_limit_passes(t *testing.T) {
	cases := []struct {
		name       string
		address    string
		advance    time.Duration
		wantFirst  int
		wantSecond int
	}{
		{name: "another address is served", address: otherAddress, wantFirst: http.StatusOK, wantSecond: http.StatusOK},
		{name: "still refused without time", address: limitAddress, wantFirst: http.StatusTooManyRequests, wantSecond: http.StatusTooManyRequests},
		{name: "one more passes after a second", address: limitAddress, advance: time.Second, wantFirst: http.StatusOK, wantSecond: http.StatusTooManyRequests},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			handler := setupLimited(t, &now, limitRate, limitedConfig(&fakeSignIn{caller: callerAdmin}))
			exhaust(t, handler, limitAddress)
			now = now.Add(c.advance)

			first := serve(handler, requestFrom(t, http.MethodGet, "/api/version", c.address))
			second := serve(handler, requestFrom(t, http.MethodGet, "/api/version", c.address))

			assert.Equal(t, c.wantFirst, first.Code)
			assert.Equal(t, c.wantSecond, second.Code)
		})
	}
}

func Test_server_limit_unlimited(t *testing.T) {
	handler, _ := setupAPI(t, Config{})

	for range 2 * limitRate {
		rec := serve(handler, requestFrom(t, http.MethodGet, "/api/version", limitAddress))
		require.Equal(t, http.StatusOK, rec.Code)
	}
}

func Test_server_limit_sockets(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	hub := blockingHub{entered: make(chan struct{}, 200)}
	handler := setupLimited(t, &now, 1000, Config{Hub: hub, SignIn: quietSignIn{&fakeSignIn{caller: callerAdmin}}})
	var wg sync.WaitGroup
	cancels := make([]context.CancelFunc, 0, 100)
	done := make([]chan struct{}, 0, 100)
	t.Cleanup(func() {
		for _, cancel := range cancels {
			cancel()
		}
		wg.Wait()
	})
	connect := func(address string) {
		ctx, cancel := context.WithCancel(t.Context())
		req := requestFrom(t, http.MethodGet, "/ws", address).WithContext(ctx)
		finished := make(chan struct{})
		cancels = append(cancels, cancel)
		done = append(done, finished)
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer close(finished)
			serve(handler, req)
		}()
	}
	for range 100 {
		connect(limitAddress)
	}
	for range 100 {
		<-hub.entered
	}

	refused := serve(handler, requestFrom(t, http.MethodGet, "/ws", limitAddress))

	assert.Equal(t, http.StatusTooManyRequests, refused.Code)
	assert.Equal(t, "1", refused.Header().Get("Retry-After"))
	var problem struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(refused.Body.Bytes(), &problem))
	assert.Equal(t, "too_many_requests", problem.Code)

	connect(otherAddress)
	<-hub.entered

	cancels[0]()
	<-done[0]
	connect(limitAddress)
	<-hub.entered
}

const tileLimit = 1200

func tiledLimitedConfig(signIn SignIn) Config {
	return withTiledSchema(limitedConfig(signIn))
}

func exhaustTiles(t *testing.T, handler http.Handler, address string) {
	t.Helper()
	for range tileLimit {
		rec := serve(handler, requestFrom(t, http.MethodGet, tileTarget, address))
		require.Equal(t, http.StatusOK, rec.Code)
	}
}

func Test_server_limit_tiles(t *testing.T) {
	versionTiles := []string{"/api/v1/table/a/tiles/title/0/0/0", "/api/v1/table/a/tiles/title"}
	namedTiles := []string{"/shop/api/table/things/tiles/a/0/0/0", "/shop/api/table/things/tiles/a"}
	cases := []struct {
		name    string
		targets []string
	}{
		{name: "tiles and descriptions", targets: []string{tileTarget, extentTarget}},
		{name: "tiles of files and of tables", targets: []string{tileTarget, fileTileTarget, fileSetTarget}},
		{name: "under a version", targets: versionTiles},
		{name: "under a named API", targets: namedTiles},
		{name: "all counted together", targets: slices.Concat([]string{tileTarget, extentTarget}, versionTiles, namedTiles)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			handler := setupLimited(t, &now, limitRate, tiledLimitedConfig(&fakeSignIn{caller: callerVisitor}))

			for i := range tileLimit {
				rec := serve(handler, requestFrom(t, http.MethodGet, c.targets[i%len(c.targets)], limitAddress))
				require.NotEqual(t, http.StatusTooManyRequests, rec.Code)
			}
			refused := serve(handler, requestFrom(t, http.MethodGet, c.targets[0], limitAddress))

			assert.Equal(t, http.StatusTooManyRequests, refused.Code)
			assert.Equal(t, "1", refused.Header().Get("Retry-After"))
			assert.JSONEq(t, `{"code":"too_many_requests"}`, refused.Body.String())
		})
	}
}

func Test_server_limit_tiles_admin(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	handler := setupLimited(t, &now, limitRate, tiledLimitedConfig(&fakeSignIn{caller: callerAdmin}))

	targets := []string{tileTarget, fileTileTarget}
	for i := range tileLimit + 1 {
		rec := serve(handler, requestFrom(t, http.MethodGet, targets[i%len(targets)], limitAddress))
		require.Equal(t, http.StatusOK, rec.Code)
	}
}

func Test_server_limit_separate(t *testing.T) {
	cases := []struct {
		name      string
		exhausted func(*testing.T, http.Handler, string)
		target    string
	}{
		{name: "tiles after the API is exhausted", exhausted: exhaust, target: tileTarget},
		{name: "the API after the tiles are exhausted", exhausted: exhaustTiles, target: "/api/version"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			handler := setupLimited(t, &now, limitRate, tiledLimitedConfig(&fakeSignIn{caller: callerVisitor}))
			c.exhausted(t, handler, limitAddress)

			rec := serve(handler, requestFrom(t, http.MethodGet, c.target, limitAddress))

			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}
