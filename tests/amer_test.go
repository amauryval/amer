package amer_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/auth/authtest"
)

const (
	createTable  = `CREATE TABLE %s (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, _version INTEGER NOT NULL, title TEXT UNIQUE)`
	cookieSecret = "0123456789abcdef0123456789abcdef"
)

var listening = regexp.MustCompile(`msg=Listening address=(\S+)`)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type counters struct {
	registered atomic.Int32
	hooked     atomic.Int32
}

func setupMigrations(name string) fstest.MapFS {
	return fstest.MapFS{"0001_" + name + ".sql": {Data: fmt.Appendf(nil, createTable, name)}}
}

// setupOptions is an instance holding the table items.
func setupOptions(t *testing.T) amer.Options {
	t.Helper()
	options := setupNewOptions(t)
	setupChanges(t, options, setupPut(t, "items", "{"+itemsFields+"}"))
	return options
}

// setupNewOptions is an instance never started.
func setupNewOptions(t *testing.T) amer.Options {
	t.Helper()
	provider := authtest.New(t, "admin")
	return amer.Options{
		WorkDir: filepath.Join(t.TempDir(), "data"),
		Logger:  slog.New(slog.DiscardHandler),
		Auth: amer.Auth{
			Provider:     "pocketid",
			Issuer:       provider.URL(),
			Audience:     authtest.ClientID,
			ClientSecret: "secret",
			RedirectURL:  "http://127.0.0.1",
			CookieSecret: cookieSecret,
		},
	}
}

func setupApp(t *testing.T, options amer.Options) (*amer.App, *syncBuffer) {
	t.Helper()
	logs := &syncBuffer{}
	options.Logger = slog.New(slog.NewTextHandler(logs, nil))
	return amer.New(options), logs
}

func setupItemFunctions(app *amer.App) {
	app.Function("add", func(w http.ResponseWriter, r *http.Request) error {
		title, err := io.ReadAll(r.Body)
		if err != nil {
			return err
		}
		if err := app.Write(r.Context(), func(tx *amer.Tx) error {
			_, err := tx.Create("items", amer.Record{"title": string(title)})
			return err
		}); err != nil {
			return err
		}
		return writeCount(r, app, w)
	})
	app.Function("refuse", func(http.ResponseWriter, *http.Request) error {
		return &amer.Refusal{Code: "locked"}
	})
}

func writeCount(r *http.Request, app *amer.App, w http.ResponseWriter) error {
	rows, err := app.Query(r.Context(), "SELECT count(*) FROM items")
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var count int
	for rows.Next() {
		if err := rows.Scan(&count); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = fmt.Fprint(w, count)
	return err
}

func listeningAddress(logs string) string {
	match := listening.FindStringSubmatch(logs)
	if match == nil {
		return ""
	}
	return match[1]
}

func startApp(t *testing.T, app *amer.App, logs *syncBuffer) (string, func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()
	require.Eventually(t, func() bool { return listeningAddress(logs.String()) != "" }, 5*time.Second, 5*time.Millisecond)
	stop := sync.OnceValue(func() error {
		cancel()
		return <-done
	})
	t.Cleanup(func() { _ = stop() })

	return "http://" + listeningAddress(logs.String()), stop
}

// asPage marks a request as a browser does those of the instance's own pages: a session refuses a
// write that does not say where it comes from.
func asPage(req *http.Request) {
	req.Header.Set("Sec-Fetch-Site", "same-origin")
}

func roundTrip(t *testing.T, client *http.Client, req *http.Request) (*http.Response, string) {
	t.Helper()
	asPage(req)
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	content, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp, string(content)
}

func call(t *testing.T, client *http.Client, method, url, host, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	require.NoError(t, err)
	if host != "" {
		req.Host = host
	}
	resp, content := roundTrip(t, client, req)

	return resp.StatusCode, content
}

func Test_App_Function(t *testing.T) {
	cases := []struct {
		name       string
		path       string
		bodies     []string
		wantStatus int
		wantBody   string
	}{
		{name: "writes then reads", path: "add", bodies: []string{"a", "b"}, wantStatus: http.StatusOK, wantBody: "2"},
		{name: "duplicate title is invalid", path: "add", bodies: []string{"a", "a"}, wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"title","code":"unique"}]}}`},
		{name: "refusal is answered with its code", path: "refuse", bodies: []string{""}, wantStatus: http.StatusUnprocessableEntity, wantBody: `{"code":"locked"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, logs := setupApp(t, setupOptions(t))
			setupItemFunctions(app)
			base, _ := startApp(t, app, logs)

			var status int
			var body string
			for _, sent := range c.bodies {
				status, body = call(t, setupAdmin(t, base), http.MethodPost, base+"/api/rpc/"+c.path, "", sent)
			}

			assert.Equal(t, c.wantStatus, status)
			assert.Equal(t, c.wantBody, body)
		})
	}
}

func Test_App_FunctionAt(t *testing.T) {
	app, logs := setupApp(t, setupOptions(t))
	app.FunctionAt("one", "GET /things/{id}", func(w http.ResponseWriter, r *http.Request) error {
		_, err := fmt.Fprint(w, r.PathValue("id"))
		return err
	})
	app.DescribeFunction("one", "Reads one record.")
	base, _ := startApp(t, app, logs)

	status, body := call(t, setupAdmin(t, base), http.MethodGet, base+"/things/42", "", "")

	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "42", body)

	status, body = call(t, setupAdmin(t, base), http.MethodGet, base+"/api/schema", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"description":"Reads one record."`)
}

func Test_App_Closed(t *testing.T) {
	cases := []struct {
		name      string
		afterStop bool
	}{
		{name: "before Run"},
		{name: "after the stop", afterStop: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, logs := setupApp(t, setupOptions(t))
			if c.afterStop {
				_, stop := startApp(t, app, logs)
				require.NoError(t, stop())
			}

			err := app.Write(t.Context(), func(*amer.Tx) error { return nil })
			assert.ErrorIs(t, err, amer.ErrClosed)
			_, err = app.Query(t.Context(), "SELECT 1")
			assert.ErrorIs(t, err, amer.ErrClosed)
			assert.ErrorIs(t, app.Send("news", nil), amer.ErrClosed)
		})
	}
}

func Test_App_Registration(t *testing.T) {
	answer := func(http.ResponseWriter, *http.Request) error { return nil }
	cases := []struct {
		name     string
		register func(app *amer.App)
		wantErrs []string
	}{
		{name: "empty name", register: func(app *amer.App) { app.Function("", answer) }, wantErrs: []string{`function "": invalid name`}},
		{name: "name starting with a digit", register: func(app *amer.App) { app.Function("1a", answer) }, wantErrs: []string{`function "1a": invalid name`}},
		{name: "name with a space", register: func(app *amer.App) { app.Function("a b", answer) }, wantErrs: []string{`function "a b": invalid name`}},
		{name: "name with an uppercase", register: func(app *amer.App) { app.Function("Bad", answer) }, wantErrs: []string{`function "Bad": invalid name`}},
		{name: "same name twice", register: func(app *amer.App) {
			app.Function("dup", answer)
			app.Function("dup", answer)
		}, wantErrs: []string{`function "dup": added twice`}},
		{name: "nil function", register: func(app *amer.App) { app.Function("nilfn", nil) }, wantErrs: []string{`function "nilfn": nil`}},
		{name: "channel with no name", register: func(app *amer.App) { app.Channel(amer.Channel{}) }, wantErrs: []string{"channel: no name"}},
		{name: "same channel twice", register: func(app *amer.App) {
			app.Channel(amer.Channel{Name: "x"})
			app.Channel(amer.Channel{Name: "x"})
		}, wantErrs: []string{`channel "x": added twice`}},
		{name: "name taken by a function at an address", register: func(app *amer.App) {
			app.Function("dup", answer)
			app.FunctionAt("dup", "GET /x", answer)
		}, wantErrs: []string{`function "dup": added twice`}},
		{name: "address under the API", register: func(app *amer.App) { app.FunctionAt("x", "GET /api/x", answer) }, wantErrs: []string{`function "x": address "GET /api/x"`}},
		{name: "two addresses that overlap", register: func(app *amer.App) {
			app.FunctionAt("a", "GET /orders/{id}", answer)
			app.FunctionAt("b", "GET /orders/{id}", answer)
		}, wantErrs: []string{`function "b": address "GET /orders/{id}"`}},
		{name: "all faults returned together", register: func(app *amer.App) {
			app.Function("", answer)
			app.Function("nilfn", nil)
		}, wantErrs: []string{`function "": invalid name`, `function "nilfn": nil`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupNewOptions(t)
			app, _ := setupApp(t, options)
			c.register(app)

			err := app.Run(t.Context())
			for _, want := range c.wantErrs {
				assert.ErrorContains(t, err, want)
			}
			assert.NoDirExists(t, options.WorkDir)
		})
	}
}

func Test_App_LateRegistration(t *testing.T) {
	cases := []struct {
		name     string
		register func(app *amer.App)
		target   string
	}{
		{name: "Function", register: func(app *amer.App) {
			app.Function("late", func(http.ResponseWriter, *http.Request) error { return nil })
		}, target: "/api/rpc/late"},
		{name: "FunctionAt", register: func(app *amer.App) {
			app.FunctionAt("late", "POST /late/{id}", func(http.ResponseWriter, *http.Request) error { return nil })
		}, target: "/late/1"},
		{name: "Channel", register: func(app *amer.App) {
			app.Channel(amer.Channel{Name: "late"})
		}, target: "/api/rpc/late"},
		{name: "Hook", register: func(app *amer.App) {
			app.Hook(amer.Hook{Table: "items", Before: func(*amer.Tx, *amer.Change) error { return nil }})
		}, target: "/api/rpc/late"},
		{name: "Plug", register: func(app *amer.App) {
			app.Plug(amer.Component{Name: "late", Register: func(a *amer.App) {
				a.Function("late", func(http.ResponseWriter, *http.Request) error { return nil })
			}})
		}, target: "/api/rpc/late"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, logs := setupApp(t, setupOptions(t))
			base, _ := startApp(t, app, logs)

			c.register(app)

			assert.Contains(t, logs.String(), "registration ignored")
			status, _ := call(t, setupAdmin(t, base), http.MethodPost, base+c.target, "", "")
			assert.Equal(t, http.StatusNotFound, status)
		})
	}
}

func Test_App_Plug(t *testing.T) {
	cases := []struct {
		name       string
		component  func(c *counters) amer.Component
		twice      bool
		wantRegs   int32
		wantHooks  int32
		wantRunErr bool
	}{
		{name: "nil Register is accepted", component: func(*counters) amer.Component {
			return amer.Component{Name: "notes", Migrations: setupMigrations("notes_items")}
		}},
		{name: "Register is called at once", component: func(c *counters) amer.Component {
			return amer.Component{Name: "notes", Migrations: setupMigrations("notes_items"), Register: func(*amer.App) { c.registered.Add(1) }}
		}, wantRegs: 1},
		{name: "a hook of Register runs on the writes", component: func(c *counters) amer.Component {
			return amer.Component{Name: "notes", Migrations: setupMigrations("notes_items"), Register: func(a *amer.App) {
				c.registered.Add(1)
				a.Hook(amer.Hook{Table: "items", Before: func(*amer.Tx, *amer.Change) error {
					c.hooked.Add(1)
					return nil
				}})
			}}
		}, wantRegs: 1, wantHooks: 1},
		{name: "a bad name stops the start", component: func(c *counters) amer.Component {
			return amer.Component{Name: "A", Migrations: setupMigrations("notes_items"), Register: func(*amer.App) { c.registered.Add(1) }}
		}, wantRegs: 1, wantRunErr: true},
		{name: "two of one name stop the start", component: func(c *counters) amer.Component {
			return amer.Component{Name: "notes", Migrations: setupMigrations("notes_items"), Register: func(*amer.App) { c.registered.Add(1) }}
		}, twice: true, wantRegs: 2, wantRunErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var counts counters
			app, logs := setupApp(t, setupOptions(t))
			app.Plug(c.component(&counts))
			if c.twice {
				app.Plug(c.component(&counts))
			}
			assert.Equal(t, c.wantRegs, counts.registered.Load())

			if c.wantRunErr {
				require.Error(t, app.Run(t.Context()))
				return
			}
			base, stop := startApp(t, app, logs)
			status, body := call(t, setupAdmin(t, base), http.MethodGet, base+"/api/schema", "", "")
			require.Equal(t, http.StatusOK, status)
			assert.Contains(t, body, `"component":"notes"`)

			require.NoError(t, app.Write(t.Context(), func(tx *amer.Tx) error {
				_, err := tx.Create("items", amer.Record{"title": "a"})
				return err
			}))
			assert.Equal(t, c.wantHooks, counts.hooked.Load())
			require.NoError(t, stop())
		})
	}
}
