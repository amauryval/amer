package amer_test

import (
	"io/fs"
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer"
)

const pageIndex = `<html><head><title>Front</title></head><body>front index</body></html>`

func setupFront() fstest.MapFS {
	return fstest.MapFS{"index.html": {Data: []byte(pageIndex)}}
}

func Test_App_Page(t *testing.T) {
	head := func(*http.Request) (amer.Page, error) { return amer.Page{}, nil }
	answer := func(http.ResponseWriter, *http.Request) error { return nil }
	cases := []struct {
		name     string
		front    fs.FS
		proxies  []string
		register func(app *amer.App)
		wantErr  string
	}{
		{name: "nil function", front: setupFront(), register: func(app *amer.App) { app.Page("/notes/{id}", nil) }, wantErr: `page "/notes/{id}": nil`},
		{name: "path under the API", front: setupFront(), register: func(app *amer.App) { app.Page("/api/x", head) }, wantErr: `page "/api/x"`},
		{name: "path under the internal space", front: setupFront(), register: func(app *amer.App) { app.Page("/admin/x", head) }, wantErr: `page "/admin/x"`},
		{name: "path of the socket", front: setupFront(), register: func(app *amer.App) { app.Page("/ws", head) }, wantErr: `page "/ws"`},
		{name: "path without a slash", front: setupFront(), register: func(app *amer.App) { app.Page("no-slash", head) }, wantErr: `page "no-slash"`},
		{name: "same path twice", front: setupFront(), register: func(app *amer.App) {
			app.Page("/notes", head)
			app.Page("/notes", head)
		}, wantErr: `page "/notes"`},
		{name: "path taken by a function at an address", front: setupFront(), register: func(app *amer.App) {
			app.FunctionAt("a", "GET /notes/{id}", answer)
			app.Page("/notes/{id}", head)
		}, wantErr: `page "/notes/{id}"`},
		{name: "page without a front", register: func(app *amer.App) { app.Page("/notes", head) }, wantErr: "a page is added without a front"},
		{name: "front without index", front: fstest.MapFS{"app.js": {Data: []byte("")}}, wantErr: "the front holds no index.html: build it first"},
		{name: "trusted proxy not an address", front: setupFront(), proxies: []string{"nope"}, wantErr: `"nope"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupNewOptions(t)
			options.Front = c.front
			options.TrustedProxies = c.proxies
			app, _ := setupApp(t, options)
			if c.register != nil {
				c.register(app)
			}

			err := app.Run(t.Context())

			assert.ErrorContains(t, err, c.wantErr)
		})
	}
}

func Test_App_Page_late(t *testing.T) {
	app, logs := setupApp(t, setupOptions(t))
	base, _ := startApp(t, app, logs)

	app.Page("/late", func(*http.Request) (amer.Page, error) { return amer.Page{}, nil })

	assert.Contains(t, logs.String(), "registration ignored")
	status, _ := call(t, setupAdmin(t, base), http.MethodGet, base+"/late", "", "")
	assert.Equal(t, http.StatusNotFound, status)
}

func Test_App_Page_serves(t *testing.T) {
	options := setupNewOptions(t)
	options.Front = setupFront()
	app, logs := setupApp(t, options)
	app.Page("/notes/{id}", func(r *http.Request) (amer.Page, error) {
		id := r.PathValue("id")
		if id != "1" {
			return amer.Page{}, amer.ErrNotFound
		}
		return amer.Page{Title: "Note " + id}, nil
	})
	app.Page("/whoami", func(r *http.Request) (amer.Page, error) {
		caller, err := amer.CallerOf(r)
		if err != nil {
			return amer.Page{}, err
		}
		title := "user"
		if !caller.SignedIn() {
			title = "visitor"
		}
		return amer.Page{Title: title}, nil
	})
	base, _ := startApp(t, app, logs)

	status, body := call(t, http.DefaultClient, http.MethodGet, base+"/notes/1", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "<title>Note 1</title>")

	status, body = call(t, http.DefaultClient, http.MethodGet, base+"/notes/2", "", "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "front index")

	status, body = call(t, http.DefaultClient, http.MethodGet, base+"/other", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "front index")

	status, body = call(t, http.DefaultClient, http.MethodGet, base+"/whoami", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "<title>visitor</title>")

	status, _ = call(t, http.DefaultClient, http.MethodGet, base+"/api/version", "", "")
	assert.Equal(t, http.StatusOK, status)
}
