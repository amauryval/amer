//go:build authdemo

package amer_test

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer"
)

func Test_App_Page_unbuiltFront(t *testing.T) {
	options := setupDemoOptions(t)
	options.Front = fstest.MapFS{"app.js": {Data: []byte("")}}
	app, logs := setupApp(t, options)
	app.Page("/notes", func(*http.Request) (amer.Page, error) { return amer.Page{Title: "Notes"}, nil })
	base, _ := startApp(t, app, logs)

	assert.Contains(t, logs.String(), "The front is not built: running without it")
	status, _ := call(t, http.DefaultClient, http.MethodGet, base+"/", "", "")
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = call(t, http.DefaultClient, http.MethodGet, base+"/notes", "", "")
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = call(t, http.DefaultClient, http.MethodGet, base+"/api/version", "", "")
	assert.Equal(t, http.StatusOK, status)
}
