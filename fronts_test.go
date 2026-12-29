package amer_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
)

func setupReadAPI(api, table, served string, field schema.VersionField) schema.Change {
	return schema.Change{API: &schema.VersionChange{API: api, Create: true,
		Put: &schema.VersionContent{Tables: []schema.VersionTable{{Name: served, Table: table,
			Allows: []string{schema.OpRead}, Fields: []schema.VersionField{field}}}}}}
}

func Test_App_twoFronts(t *testing.T) {
	options := setupOptions(t)
	setupChanges(t, options,
		setupPut(t, "items", `{`+itemsFields+`,"api":true,"public":{"fields":["title"]}}`),
		setupPut(t, "notes", `{"fields":[{"name":"text","type":"text"}],"api":true,"public":{"fields":["text"]}}`),
		schema.Change{Function: "orders", Access: schema.FunctionAccess{Public: true}},
		schema.Change{Function: "seed", Access: schema.FunctionAccess{Public: true}},
		setupReadAPI("one", "items", "entries", schema.VersionField{Name: "heading", Field: "title"}),
		setupReadAPI("two", "notes", "pages", schema.VersionField{Name: "body", Field: "text"}),
	)
	options.BasePath = "/amer"
	options.Front = setupFront()
	app, logs := setupApp(t, options)
	app.FunctionAt("orders", "GET /api/orders", func(w http.ResponseWriter, _ *http.Request) error {
		_, err := fmt.Fprint(w, "orders")
		return err
	})
	app.FunctionAt("seed", "GET /api/seed", func(_ http.ResponseWriter, r *http.Request) error {
		return app.Write(r.Context(), func(tx *amer.Tx) error {
			if _, err := tx.Create("items", amer.Record{"title": "a"}); err != nil {
				return err
			}
			_, err := tx.Create("notes", amer.Record{"text": "n"})
			return err
		})
	})
	base, _ := startApp(t, app, logs)

	status, _ := call(t, http.DefaultClient, http.MethodGet, base+"/api/seed", "", "")
	require.Equal(t, http.StatusOK, status)

	status, body := call(t, http.DefaultClient, http.MethodGet, base+"/api/orders", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "orders", body)
	status, _ = call(t, http.DefaultClient, http.MethodGet, base+"/amer/api/version", "", "")
	assert.Equal(t, http.StatusOK, status)

	status, body = call(t, http.DefaultClient, http.MethodGet, base+"/amer/one/api/table/entries", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"heading":"a"`)
	assert.NotContains(t, body, `"title"`)
	status, _ = call(t, http.DefaultClient, http.MethodGet, base+"/amer/one/api/table/pages", "", "")
	assert.Equal(t, http.StatusNotFound, status)

	status, body = call(t, http.DefaultClient, http.MethodGet, base+"/amer/two/api/table/pages", "", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"body":"n"`)
	assert.NotContains(t, body, `"text"`)
	status, _ = call(t, http.DefaultClient, http.MethodGet, base+"/amer/two/api/table/entries", "", "")
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = call(t, http.DefaultClient, http.MethodPost, base+"/amer/one/api/table/entries", "", `{"heading":"b"}`)
	assert.Equal(t, http.StatusUnauthorized, status, "a visitor writes nowhere")
	_, body = call(t, http.DefaultClient, http.MethodGet, base+"/amer/one/api/table/entries", "", "")
	assert.Equal(t, 1, strings.Count(body, `"heading"`))

	wantStatus, wantBody := call(t, http.DefaultClient, http.MethodGet, base+"/nothing-here", "", "")
	status, body = call(t, http.DefaultClient, http.MethodGet, base+"/one/api/table/entries", "", "")
	assert.Equal(t, wantStatus, status)
	assert.Equal(t, wantBody, body)
}
