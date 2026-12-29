package amer_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
)

func setupShopChange() schema.Change {
	return schema.Change{API: &schema.VersionChange{API: "shop", Create: true,
		Put: &schema.VersionContent{Tables: []schema.VersionTable{{Name: "a", Table: "items", Allows: []string{schema.OpRead}}}}}}
}

func setupListFunction(app *amer.App) {
	app.FunctionAt("list", "GET /shop/list", func(w http.ResponseWriter, _ *http.Request) error {
		_, err := fmt.Fprint(w, "list")
		return err
	})
}

func Test_App_checkTakenAPIs(t *testing.T) {
	options := setupOptions(t)
	setupChanges(t, options, setupShopChange())
	app, _ := setupApp(t, options)
	setupListFunction(app)

	err := app.Run(t.Context())

	require.Error(t, err)
	assert.ErrorContains(t, err, `"shop"`)
	assert.ErrorContains(t, err, "list")
}

func Test_App_checkTakenAPIs_basePath(t *testing.T) {
	options := setupOptions(t)
	setupChanges(t, options, setupShopChange(), schema.Change{Function: "list", Access: schema.FunctionAccess{Public: true}})
	options.BasePath = "/amer"
	options.Front = setupFront()
	app, logs := setupApp(t, options)
	setupListFunction(app)
	base, _ := startApp(t, app, logs)

	status, body := call(t, http.DefaultClient, http.MethodGet, base+"/shop/list", "", "")

	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "list", body)
}
