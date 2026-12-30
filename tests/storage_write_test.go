package amer_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func Test_App_Write_unrestricted(t *testing.T) {
	options := setupNewOptions(t)
	setupChanges(t, options, setupPut(t, "secrets", `{"fields":[{"name":"title","type":"text"}]}`))
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)

	require.NoError(t, app.Write(t.Context(), func(tx *amer.Tx) error {
		_, err := tx.Create("secrets", amer.Record{"title": "a"})
		return err
	}))

	status, _ := call(t, setupBrowser(t), http.MethodGet, base+"/api/table/secrets", "", "")
	assert.Equal(t, http.StatusNotFound, status)
	status, body := call(t, setupAdmin(t, base), http.MethodGet, base+"/api/table/secrets", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"a"`)
	require.NoError(t, stop())
}
