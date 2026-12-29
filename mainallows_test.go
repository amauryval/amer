package amer_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func setupItemsApp(t *testing.T, allows map[string][]string) (string, *http.Client) {
	t.Helper()
	options := setupNewOptions(t)
	changes := []schema.Change{setupPut(t, "items", `{`+itemsFields+`,"api":true}`)}
	if allows != nil {
		changes = append(changes, schema.Change{API: &schema.VersionChange{Allows: allows}})
	}
	setupChanges(t, options, changes...)
	app, logs := setupApp(t, options)
	setupItemFunctions(app)
	base, _ := startApp(t, app, logs)
	return base, setupAdmin(t, base)
}

func Test_App_Allows(t *testing.T) {
	base, admin := setupItemsApp(t, map[string][]string{"items": {schema.OpRead}})

	status, _ := call(t, admin, http.MethodPost, base+"/api/rpc/add", "", "a")
	require.Equal(t, http.StatusOK, status)
	status, body := call(t, admin, http.MethodGet, base+"/api/table/items", "", "")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"title":"a"`)

	status, _ = call(t, admin, http.MethodPost, base+"/api/table/items", "", `{"title":"b"}`)
	assert.Equal(t, http.StatusMethodNotAllowed, status)
	status, _ = call(t, admin, http.MethodPost, base+"/api/table/items?as=admin", "", `{"title":"b"}`)
	assert.Equal(t, http.StatusCreated, status)
}
