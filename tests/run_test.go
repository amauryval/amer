package amer_test

import (
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
)

func Test_App_Run(t *testing.T) {
	cases := []struct {
		name        string
		host        string
		wantForeign int
	}{
		{name: "127.0.0.1 answers a foreign host", host: "127.0.0.1", wantForeign: http.StatusOK},
		{name: "::1 answers a foreign host", host: "::1", wantForeign: http.StatusOK},
		{name: "localhost answers a foreign host", host: "localhost", wantForeign: http.StatusOK},
		{name: "0.0.0.0 serves", host: "0.0.0.0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupOptions(t)
			options.Host = c.host
			app, logs := setupApp(t, options)

			base, stop := startApp(t, app, logs)
			if c.wantForeign != 0 {
				status, _ := call(t, setupBrowser(t), http.MethodGet, base+"/api/version", "example.test", "")
				assert.Equal(t, c.wantForeign, status)
			}
			require.NoError(t, stop())
		})
	}
}

func Test_App_Run_Settings(t *testing.T) {
	cases := []struct {
		name    string
		auth    amer.Auth
		host    string
		wantErr string
	}{
		{name: "without settings", wantErr: "sign-in: missing AUTH_PROVIDER, AUTH_ISSUER, AUTH_AUDIENCE, AUTH_REDIRECT_URL, AUTH_CLIENT_SECRET, AUTH_COOKIE_SECRET or AUTH_COOKIE_SECRET_FILE"},
		{name: "simulated sign-in on a host that is not loopback", auth: amer.Auth{Demo: true}, host: "0.0.0.0", wantErr: "it runs on a loopback host only"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupNewOptions(t)
			options.Auth = c.auth
			options.Host = c.host
			app, _ := setupApp(t, options)

			err := app.Run(t.Context())

			assert.ErrorContains(t, err, c.wantErr)
			assert.NoDirExists(t, options.WorkDir)
		})
	}
}

func Test_App_Run_Stop(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	started := make(chan struct{})
	release := make(chan struct{})
	app.Function("slow", func(w http.ResponseWriter, r *http.Request) error {
		close(started)
		<-release
		if err := app.Write(r.Context(), func(tx *amer.Tx) error {
			_, err := tx.Create("items", amer.Record{"title": "kept"})
			return err
		}); err != nil {
			return err
		}
		_, err := io.WriteString(w, "done")
		return err
	})
	base, stop := startApp(t, app, logs)

	admin := setupAdmin(t, base)

	type answer struct {
		status int
		body   string
		err    error
	}
	answered := make(chan answer, 1)
	go func() {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, base+"/api/rpc/slow", nil)
		if err != nil {
			answered <- answer{err: err}
			return
		}
		asPage(req)
		resp, err := admin.Do(req)
		if err != nil {
			answered <- answer{err: err}
			return
		}
		defer func() { _ = resp.Body.Close() }()
		content, err := io.ReadAll(resp.Body)
		answered <- answer{status: resp.StatusCode, body: string(content), err: err}
	}()
	select {
	case <-started:
	case early := <-answered:
		require.FailNow(t, "the function was not called", "%+v", early)
	}

	stopped := make(chan error, 1)
	go func() { stopped <- stop() }()
	require.Eventually(t, func() bool { return strings.Contains(logs.String(), "Stopping") }, 5*time.Second, 5*time.Millisecond)
	close(release)

	got := <-answered
	require.NoError(t, got.err)
	assert.Equal(t, http.StatusOK, got.status)
	assert.Equal(t, "done", got.body)

	require.NoError(t, <-stopped)

	reopened, reopenedLogs := setupApp(t, options)
	_, stopReopened := startApp(t, reopened, reopenedLogs)
	rows, err := reopened.Query(t.Context(), "SELECT title FROM items")
	require.NoError(t, err)
	var titles []string
	for rows.Next() {
		var title string
		require.NoError(t, rows.Scan(&title))
		titles = append(titles, title)
	}
	require.NoError(t, rows.Err())
	require.NoError(t, rows.Close())
	assert.Equal(t, []string{"kept"}, titles)
	require.NoError(t, stopReopened())
}

func Test_App_Run_PortTaken(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = occupied.Close() })

	options := setupOptions(t)
	options.Port = occupied.Addr().(*net.TCPAddr).Port
	app, _ := setupApp(t, options)

	require.ErrorContains(t, app.Run(t.Context()), "listen")

	setupChanges(t, options) // the database is let go
}

func Test_App_Run_Locked(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	_, stop := startApp(t, app, logs)

	other, _ := setupApp(t, options)
	assert.ErrorIs(t, other.Run(t.Context()), amer.ErrLocked)
	require.NoError(t, stop())
}

func Test_App_Run_MissingFunctions(t *testing.T) {
	cases := []struct {
		name      string
		public    []string
		register  bool
		wantCount int
	}{
		{name: "a public function the binary lacks is warned", public: []string{"contact"}, wantCount: 1},
		{name: "each public function the binary lacks is warned", public: []string{"contact", "search"}, wantCount: 2},
		{name: "a function the binary has is not warned", public: []string{"contact"}, register: true},
		{name: "a private function is not warned"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupOptions(t)
			for _, name := range c.public {
				setupChanges(t, options, schema.Change{Function: name, Access: schema.FunctionAccess{Public: true}})
			}
			app, logs := setupApp(t, options)
			if c.register {
				app.Function("contact", func(http.ResponseWriter, *http.Request) error { return nil })
			}

			_, stop := startApp(t, app, logs)
			require.NoError(t, stop())

			assert.Equal(t, c.wantCount, strings.Count(logs.String(), "The schema opens a function this binary does not have"))
			if c.wantCount > 0 {
				assert.Contains(t, logs.String(), "function=contact")
			}
		})
	}
}
