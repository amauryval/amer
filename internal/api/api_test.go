package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type fakeState struct {
	status store.Status
	err    error
}

func (s fakeState) Status(context.Context) (store.Status, error) {
	return s.status, s.err
}

type fakeSignIn struct {
	caller   auth.Caller
	handlers auth.Handlers
	origin   string
	asked    int
}

func (s *fakeSignIn) Caller(http.ResponseWriter, *http.Request) auth.Caller {
	s.asked++
	return s.caller
}

func (s *fakeSignIn) Session(w http.ResponseWriter, _ *http.Request) (auth.Caller, func(context.Context) auth.Caller) {
	s.asked++
	http.SetCookie(w, &http.Cookie{Name: "sid", Value: "1"})
	return s.caller, func(context.Context) auth.Caller { return s.caller }
}

func (s *fakeSignIn) Handlers() auth.Handlers {
	return s.handlers
}

func (s *fakeSignIn) ProviderOrigin() string {
	return s.origin
}

func setupAPI(t *testing.T, config Config) (http.Handler, *bytes.Buffer) {
	t.Helper()
	logs := &bytes.Buffer{}
	config.Logger = slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	if config.State == nil {
		config.State = fakeState{}
	}
	if config.Schema == nil {
		config.Schema = &fakeSchema{}
	}
	if config.SignIn == nil {
		config.SignIn = &fakeSignIn{caller: callerAdmin}
	}
	if config.Hub == nil {
		config.Hub = &fakeHub{}
	}
	if config.MaxFileBytes == nil {
		config.MaxFileBytes = func() int64 { return 1 << 20 }
	}
	return New(config), logs
}

func answerWith(status int, location string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: "1"})
		if location != "" {
			w.Header().Set("Location", location)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, "body")
	}
}

func setupAdmin() fstest.MapFS {
	return fstest.MapFS{
		"index.html":  {Data: []byte("<html>admin</html>")},
		"assets/a.js": {Data: []byte("console.log('a')")},
		"secret.txt":  {Data: []byte("outside")},
	}
}

func setupRequest(t *testing.T, method, target, body string, headers map[string]string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	req.Host = "localhost"
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	return req
}

func serve(handler http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func answerNothing(http.ResponseWriter, *http.Request) error {
	return nil
}

func failWith(err error) func(http.ResponseWriter, *http.Request) error {
	return func(http.ResponseWriter, *http.Request) error {
		return err
	}
}

func readBody(_ http.ResponseWriter, r *http.Request) error {
	_, err := io.ReadAll(r.Body)
	return err
}

func Test_server_call(t *testing.T) {
	cases := []struct {
		name       string
		fn         func(http.ResponseWriter, *http.Request) error
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "refusal with its params",
			fn:         failWith(&store.Refusal{Code: "locked", Params: map[string]any{"by": "x"}}),
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   `{"code":"locked","params":{"by":"x"}}`,
		},
		{
			name:       "conflict with the current record",
			fn:         failWith(&store.ConflictError{Current: store.Record{"title": "a"}}),
			wantStatus: http.StatusConflict,
			wantBody:   `{"code":"conflict","params":{"current":{"title":"a"}}}`,
		},
		{
			name:       "unknown table",
			fn:         failWith(fmt.Errorf("write: %w", store.ErrUnknownTable)),
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid"}`,
		},
		{
			name:       "invalid write with its problems",
			fn:         failWith(&store.InvalidError{Problems: []schema.Problem{{Path: "title", Code: schema.CodeUnique}}}),
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid","params":{"problems":[{"path":"title","code":"unique"}]}}`,
		},
		{
			name:       "delete refused by a record pointing at it",
			fn:         failWith(&store.ReferencedError{Table: "items", Field: "parent_id"}),
			wantStatus: http.StatusConflict,
			wantBody:   `{"code":"referenced","params":{"table":"items","field":"parent_id"}}`,
		},
		{
			name:       "constraint, wrapped",
			fn:         failWith(fmt.Errorf("insert: %w", store.ErrConstraint)),
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"code":"invalid"}`,
		},
		{
			name:       "not found",
			fn:         failWith(store.ErrNotFound),
			wantStatus: http.StatusNotFound,
			wantBody:   `{"code":"not_found"}`,
		},
		{
			name:       "store closed",
			fn:         failWith(store.ErrClosed),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `{"code":"unavailable"}`,
		},
		{
			name:       "body over the limit",
			fn:         readBody,
			body:       strings.Repeat("a", maxBodyBytes+1),
			wantStatus: http.StatusRequestEntityTooLarge,
			wantBody:   `{"code":"too_large"}`,
		},
		{
			name:       "unexpected error hides its cause",
			fn:         failWith(errors.New("disk on fire")),
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"code":"internal"}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, logs := setupAPI(t, Config{Functions: map[string]Function{"f": {Serve: c.fn}}})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			if c.wantStatus == http.StatusInternalServerError {
				assert.Contains(t, logs.String(), "disk on fire")
				assert.Contains(t, logs.String(), "method=POST")
				assert.Contains(t, logs.String(), "path=/api/rpc/f")
			}
		})
	}
}

func Test_server_call_panic(t *testing.T) {
	cases := []struct {
		name      string
		value     any
		wantAbort bool
	}{
		{name: "panic with a value is answered 500", value: "boom"},
		{name: "http.ErrAbortHandler passes through", value: http.ErrAbortHandler, wantAbort: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, logs := setupAPI(t, Config{Functions: map[string]Function{"f": {Serve: func(http.ResponseWriter, *http.Request) error {
				panic(c.value)
			}}}})
			req := setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil)

			if c.wantAbort {
				assert.PanicsWithValue(t, http.ErrAbortHandler, func() { serve(handler, req) })
				return
			}
			rec := serve(handler, req)

			assert.Equal(t, http.StatusInternalServerError, rec.Code)
			assert.JSONEq(t, `{"code":"internal"}`, rec.Body.String())
			assert.Contains(t, logs.String(), "function panicked")
			assert.Contains(t, logs.String(), "goroutine")
		})
	}
}

func Test_server_call_afterAnswer(t *testing.T) {
	handler, logs := setupAPI(t, Config{Functions: map[string]Function{"f": {Serve: func(w http.ResponseWriter, _ *http.Request) error {
		if _, err := io.WriteString(w, "partial"); err != nil {
			return err
		}
		return errors.New("late")
	}}}})

	rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "partial", rec.Body.String())
	assert.Contains(t, logs.String(), "function failed after its answer began")
	assert.Contains(t, logs.String(), "level=ERROR")
}

func Test_server_call_clientGone(t *testing.T) {
	handler, logs := setupAPI(t, Config{Functions: map[string]Function{"f": {Serve: failWith(context.Canceled)}}})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req := setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil).WithContext(ctx)

	rec := serve(handler, req)

	assert.Empty(t, rec.Body.String())
	assert.NotContains(t, logs.String(), "level=ERROR")
}

func Test_server_call_flush(t *testing.T) {
	cases := []struct {
		name  string
		flush func(w http.ResponseWriter) error
	}{
		{name: "response controller", flush: func(w http.ResponseWriter) error {
			return http.NewResponseController(w).Flush()
		}},
		{name: "http.Flusher", flush: func(w http.ResponseWriter) error {
			w.(http.Flusher).Flush()
			return nil
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Functions: map[string]Function{"f": {Serve: func(w http.ResponseWriter, _ *http.Request) error {
				if _, err := io.WriteString(w, "chunk"); err != nil {
					return err
				}
				return c.flush(w)
			}}}})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.True(t, rec.Flushed)
			assert.Equal(t, "chunk", rec.Body.String())
		})
	}
}
