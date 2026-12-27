package amer_test

import (
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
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
			options := setupOptions(t)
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

	rows, err := app.Query(t.Context(), "SELECT title FROM items")
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var titles []string
	for rows.Next() {
		var title string
		require.NoError(t, rows.Scan(&title))
		titles = append(titles, title)
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, []string{"kept"}, titles)

	require.NoError(t, <-stopped)
}

func Test_App_Run_PortTaken(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = occupied.Close() })

	options := setupOptions(t)
	options.Port = occupied.Addr().(*net.TCPAddr).Port
	app, _ := setupApp(t, options)

	require.ErrorContains(t, app.Run(t.Context()), "listen")

	reopened, _ := setupApp(t, options)
	require.NoError(t, reopened.Migrate(t.Context()))
}

func Test_App_Run_Locked(t *testing.T) {
	options := setupOptions(t)
	app, logs := setupApp(t, options)
	_, stop := startApp(t, app, logs)

	other, _ := setupApp(t, options)
	assert.ErrorIs(t, other.Migrate(t.Context()), amer.ErrLocked)
	require.NoError(t, stop())
}

func Test_App_Migrate(t *testing.T) {
	options := setupOptions(t)
	app, _ := setupApp(t, options)
	require.NoError(t, app.Migrate(t.Context()))
	require.NoError(t, app.Migrate(t.Context()))

	running, logs := setupApp(t, options)
	base, stop := startApp(t, running, logs)
	status, body := call(t, setupAdmin(t, base), http.MethodGet, base+"/api/status", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"items"`)
	require.NoError(t, stop())
}

func Test_App_Run_MissingFunctions(t *testing.T) {
	const (
		publicContact          = `/* amer {"functions":{"contact":{"public":true}}} */`
		publicContactAndSearch = `/* amer {"functions":{"contact":{"public":true},"search":{"public":true}}} */`
		privateContact         = `/* amer {"functions":{"contact":{"public":false}}} */`
	)
	cases := []struct {
		name      string
		block     string
		register  bool
		migrate   bool
		wantCount int
	}{
		{name: "a public function the binary lacks is warned", block: publicContact, wantCount: 1},
		{name: "each public function the binary lacks is warned", block: publicContactAndSearch, wantCount: 2},
		{name: "a function the binary has is not warned", block: publicContact, register: true},
		{name: "a private function is not warned", block: privateContact},
		{name: "Migrate warns of nothing", block: publicContact, migrate: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupOptions(t)
			options.Host = "127.0.0.1"
			migrations := setupMigrations("items")
			migrations["0002_open.sql"] = &fstest.MapFile{Data: []byte(c.block)}
			options.Migrations = migrations
			app, logs := setupApp(t, options)
			if c.register {
				app.Function("contact", func(http.ResponseWriter, *http.Request) error { return nil })
			}

			if c.migrate {
				require.NoError(t, app.Migrate(t.Context()))
			} else {
				_, stop := startApp(t, app, logs)
				require.NoError(t, stop())
			}

			assert.Equal(t, c.wantCount, strings.Count(logs.String(), "A migration opens a function this binary does not have"))
			if c.wantCount > 0 {
				assert.Contains(t, logs.String(), "function=contact")
			}
		})
	}
}
