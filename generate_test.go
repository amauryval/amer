package amer_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken") }

const itemsType = "    items: {\n        id: string\n        title: string | null\n    }"

func Test_App_GenerateTypeScript(t *testing.T) {
	options := setupOptions(t)
	setupChanges(t, options, setupPut(t, "items", `{`+itemsFields+`,"api":true,"public":{"fields":["title"],"where":{}}}`))
	app, logs := setupApp(t, options)
	_, stop := startApp(t, app, logs)
	beside := amer.New(options)
	var running, stopped bytes.Buffer

	require.NoError(t, beside.GenerateTypeScript(t.Context(), &running), "while an instance runs")
	require.NoError(t, stop())
	require.NoError(t, beside.GenerateTypeScript(t.Context(), &stopped))

	assert.Contains(t, running.String(), itemsType)
	assert.Equal(t, running.String(), stopped.String())
	assert.ErrorContains(t, beside.GenerateTypeScript(t.Context(), brokenWriter{}), "broken")
}

func Test_App_GenerateTypeScript_noDatabase(t *testing.T) {
	options := setupNewOptions(t)
	var written bytes.Buffer

	err := amer.New(options).GenerateTypeScript(t.Context(), &written)

	assert.ErrorContains(t, err, "no database to read")
	assert.Empty(t, written.String())
	assert.NoDirExists(t, options.WorkDir)
}
