package amer_test

import (
	"bytes"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
)

var adminAddress = regexp.MustCompile(`admin=(\S+)`)

func Test_App_BasePath(t *testing.T) {
	options := setupOptions(t)
	setupChanges(t, options, schema.Change{Function: "orders", Access: schema.FunctionAccess{Public: true}})
	options.BasePath = "/amer"
	options.Front = setupFront()
	app, logs := setupApp(t, options)
	app.FunctionAt("orders", "GET /api/orders", func(w http.ResponseWriter, _ *http.Request) error {
		_, err := fmt.Fprint(w, "orders")
		return err
	})
	base, _ := startApp(t, app, logs)

	status, _ := call(t, http.DefaultClient, http.MethodGet, base+"/amer/api/version", "", "")
	assert.Equal(t, http.StatusOK, status)
	status, body := call(t, http.DefaultClient, http.MethodGet, base+"/api/orders", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "orders", body)
	wantStatus, wantBody := call(t, http.DefaultClient, http.MethodGet, base+"/nothing-here", "", "")
	status, body = call(t, http.DefaultClient, http.MethodGet, base+"/api/version", "", "")
	assert.Equal(t, wantStatus, status)
	assert.Equal(t, wantBody, body)

	match := adminAddress.FindStringSubmatch(logs.String())
	require.Len(t, match, 2)
	assert.True(t, strings.HasSuffix(match[1], "/amer/admin/"), match[1])
}

func Test_App_BasePath_refused(t *testing.T) {
	answer := func(http.ResponseWriter, *http.Request) error { return nil }
	cases := []struct {
		name     string
		basePath string
		register func(app *amer.App)
		wantErr  string
	}{
		{name: "prefix without a slash", basePath: "amer", wantErr: `"amer"`},
		{name: "prefix with a trailing slash", basePath: "/amer/", wantErr: `"/amer/"`},
		{name: "function under the prefix", basePath: "/amer", register: func(app *amer.App) {
			app.FunctionAt("x", "GET /amer/x", answer)
		}, wantErr: `function "x": address "GET /amer/x"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupNewOptions(t)
			options.BasePath = c.basePath
			app, _ := setupApp(t, options)
			if c.register != nil {
				c.register(app)
			}

			assert.ErrorContains(t, app.Run(t.Context()), c.wantErr)
			var written bytes.Buffer
			assert.ErrorContains(t, app.GenerateTypeScript(t.Context(), &written), c.wantErr)
			assert.Empty(t, written.String())
			assert.NoDirExists(t, options.WorkDir)
		})
	}
}

func Test_App_AppHomePath_refused(t *testing.T) {
	for _, path := range []string{"app/", "https://example.test/", "//example.test/", `/\example.test/`, "/%zz", "/app?x=1", "/app#top"} {
		t.Run(path, func(t *testing.T) {
			workDir := filepath.Join(t.TempDir(), "data")
			app := amer.New(amer.Options{WorkDir: workDir, AppHomePath: path})

			assert.ErrorContains(t, app.Run(t.Context()), "app home path")
			assert.NoDirExists(t, workDir)
		})
	}
}
