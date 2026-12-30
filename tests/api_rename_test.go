package amer_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
)

func versionIn(t *testing.T, body string) int {
	t.Helper()
	var got struct{ Version int }
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	return got.Version
}

func Test_App_APIRename(t *testing.T) {
	base, admin := setupItemsApp(t, nil)
	status, body := call(t, admin, http.MethodPost, base+"/api/table/items", "", `{"title":"a"}`)
	require.Equal(t, http.StatusCreated, status)
	var created struct{ Item amer.Record }
	require.NoError(t, json.Unmarshal([]byte(body), &created))
	id := created.Item["id"].(string)

	status, body = call(t, admin, http.MethodPost, base+"/api/apis", "",
		`{"version":1,"name":"shop","tables":[{"name":"a","table":"items","allows":["read","create"],"fields":[{"name":"title","field":"title"}]}]}`)
	require.Equal(t, http.StatusCreated, status)
	version := versionIn(t, body)
	status, body = call(t, admin, http.MethodPut, base+"/api/apis/shop/name", "",
		fmt.Sprintf(`{"version":%d,"name":"store"}`, version))
	require.Equal(t, http.StatusOK, status)
	version = versionIn(t, body)

	status, _ = call(t, admin, http.MethodGet, base+"/store/api/table/a", "", "")
	assert.Equal(t, http.StatusOK, status)
	status, _ = call(t, admin, http.MethodGet, base+"/shop/api/table/a", "", "")
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = call(t, admin, http.MethodDelete, base+"/store/api/table/a/"+id+"?_version=1", "", "")
	assert.Equal(t, http.StatusMethodNotAllowed, status)
	status, _ = call(t, admin, http.MethodDelete, base+"/api/table/items/"+id+"?_version=1", "", "")
	assert.Equal(t, http.StatusNoContent, status)

	status, _ = call(t, admin, http.MethodPut, base+"/api/apis/main/name", "",
		fmt.Sprintf(`{"version":%d,"name":"x"}`, version))
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = call(t, admin, http.MethodPut, base+"/api/apis/nope/name", "",
		fmt.Sprintf(`{"version":%d,"name":"x"}`, version))
	assert.Equal(t, http.StatusNotFound, status)
}

func Test_App_mainCreateOnly(t *testing.T) {
	base, admin := setupItemsApp(t, map[string][]string{"items": {schema.OpCreate}})

	status, _ := call(t, admin, http.MethodGet, base+"/api/table/items", "", "")
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = call(t, admin, http.MethodGet, base+"/api/table/items?as=admin", "", "")
	assert.Equal(t, http.StatusOK, status)
	status, _ = call(t, admin, http.MethodGet, base+"/api/v1/table/items?as=admin", "", "")
	assert.Equal(t, http.StatusNotFound, status)
}
