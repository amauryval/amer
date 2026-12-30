package amer_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/schema"
)

type callerAnswer struct {
	ID            string
	Administrator bool
}

func answerCaller(w http.ResponseWriter, r *http.Request) error {
	caller, err := amer.CallerOf(r)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(callerAnswer{ID: caller.ID, Administrator: caller.Administrator})
}

func authorID(who *amer.Caller) string {
	if who == nil {
		return "nil"
	}
	return who.ID
}

func Test_CallerOf_unserved(t *testing.T) {
	caller, err := amer.CallerOf(httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Error(t, err)
	assert.Zero(t, caller)
}

func Test_App_CallerOf(t *testing.T) {
	options := setupOptions(t)
	setupChanges(t, options, schema.Change{Function: "who", Access: schema.FunctionAccess{Public: true}})
	app, logs := setupApp(t, options)
	app.Function("who", answerCaller)
	setupItemFunctions(app)
	var mu sync.Mutex
	var authors []string
	app.Hook(amer.Hook{Table: "items", Before: func(_ *amer.Tx, c *amer.Change) error {
		mu.Lock()
		defer mu.Unlock()
		authors = append(authors, authorID(c.Author))
		return nil
	}})
	base, _ := startApp(t, app, logs)
	admin := setupAdmin(t, base)

	status, body := call(t, admin, http.MethodPost, base+"/api/rpc/who", "", "")
	require.Equal(t, http.StatusOK, status)
	var administrator callerAnswer
	require.NoError(t, json.Unmarshal([]byte(body), &administrator))
	assert.NotEmpty(t, administrator.ID)
	assert.True(t, administrator.Administrator)

	status, _ = call(t, admin, http.MethodPost, base+"/api/rpc/add", "", "a")
	require.Equal(t, http.StatusOK, status)
	status, _ = call(t, admin, http.MethodPost, base+"/api/table/items", "", `{"title":"b"}`)
	require.Equal(t, http.StatusCreated, status)
	require.NoError(t, app.Write(t.Context(), func(tx *amer.Tx) error {
		_, err := tx.Create("items", amer.Record{"title": "c"})
		return err
	}))

	mu.Lock()
	assert.Equal(t, []string{administrator.ID, administrator.ID, "nil"}, authors)
	mu.Unlock()

	status, body = call(t, &http.Client{}, http.MethodPost, base+"/api/rpc/who", "", "")
	require.Equal(t, http.StatusOK, status)
	var visitor callerAnswer
	require.NoError(t, json.Unmarshal([]byte(body), &visitor))
	assert.Empty(t, visitor.ID)
	assert.False(t, visitor.Administrator)
}
