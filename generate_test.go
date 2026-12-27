package amer_test

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken") }

func Test_App_GenerateTypeScript(t *testing.T) {
	cases := []struct {
		name    string
		script  string
		broken  bool
		wantErr string
	}{
		{name: "the tables of the migrations and of a component", script: `/* amer {"tables":{"items":{"api":true,"public":{"fields":["title"],"where":{}}},"lib_a":{"api":true,"public":{"fields":["title"],"where":{}}}}} */`},
		{name: "a migration that fails", script: "nonsense", wantErr: "nonsense"},
		{name: "a writer that fails", script: "/* amer {} */", broken: true, wantErr: "broken"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			temp := t.TempDir()
			t.Setenv("TMPDIR", temp)
			options := setupOptions(t)
			options.Migrations.(fstest.MapFS)["0002_open.sql"] = &fstest.MapFile{Data: []byte(c.script)}
			app, _ := setupApp(t, options)
			app.Plug(amer.Component{Name: "lib", Migrations: setupMigrations("lib_a")})
			var written bytes.Buffer

			var err error
			if c.broken {
				err = app.GenerateTypeScript(t.Context(), brokenWriter{})
			} else {
				err = app.GenerateTypeScript(t.Context(), &written)
			}

			assert.NoDirExists(t, options.WorkDir)
			left, readErr := os.ReadDir(temp)
			require.NoError(t, readErr)
			assert.Empty(t, left)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				assert.Empty(t, written.String())
				return
			}
			require.NoError(t, err)
			assert.Contains(t, written.String(), "    items: {\n        id: string\n        title: string | null\n    }")
			assert.Contains(t, written.String(), "    lib_a: {")
		})
	}
}
