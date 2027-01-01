package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/settings"
	"github.com/amauryval/amer/internal/store"
)

const notObjectBody = `{"code":"invalid","params":{"problems":[{"path":"","code":"type","params":{"type":"object"}}]}}`

const settingsDocument = `{"tile_rate":1200,"export_rate":10,"export_concurrent":5,"socket_concurrent":100,"archive_keep_days":7,"archive_keep_weeks":4,"archive_keep_others":5,"unheld_days":1,"job_history":20,"map_view":"","max_file_mb":50,"archive_every":1,"archive_at":"03:00","rate_limit":300,"map_style":"https://tiles.openfreemap.org/styles/liberty"}`

type fakeSettings struct {
	values settings.Values
	err    error
	patch  map[string]any
}

func (s *fakeSettings) Current() settings.Values {
	return s.values
}

func (s *fakeSettings) Change(_ context.Context, patch map[string]any) (settings.Values, error) {
	s.patch = patch
	return s.values, s.err
}

type memorySettings struct{ kept map[string]string }

func (m *memorySettings) ReadSettings(context.Context) (map[string]string, error) {
	return m.kept, nil
}

func (m *memorySettings) WriteSettings(_ context.Context, changed map[string]string, removed []string) error {
	for name, value := range changed {
		m.kept[name] = value
	}
	for _, name := range removed {
		delete(m.kept, name)
	}
	return nil
}

func setupSettingsAPI(t *testing.T, signIn SignIn, settingsOf Settings) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{SignIn: signIn, Settings: settingsOf})
	return handler
}

func Test_server_settings(t *testing.T) {
	cases := []struct {
		name       string
		method     string
		body       string
		caller     auth.Caller
		err        error
		wantStatus int
		wantBody   string
		wantAllow  string
		wantPatch  map[string]any
	}{
		{name: "the settings read", method: http.MethodGet, caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: settingsDocument},
		{name: "a patch gives all of them back", method: http.MethodPatch, body: `{"rate_limit":0}`, caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: settingsDocument, wantPatch: map[string]any{"rate_limit": json.Number("0")}},
		{name: "a patch changes the map style", method: http.MethodPatch, body: `{"map_style":"https://tiles.example.test/styles/dark"}`, caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: settingsDocument, wantPatch: map[string]any{"map_style": "https://tiles.example.test/styles/dark"}},
		{name: "an invalid value", method: http.MethodPatch, body: `{"max_file_mb":0}`, caller: callerAdmin,
			err:        &store.InvalidError{Problems: []schema.Problem{{Path: "max_file_mb", Code: schema.CodeMin, Params: map[string]any{"min": 1}}}},
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"max_file_mb","code":"min","params":{"min":1}}]}}`,
			wantPatch: map[string]any{"max_file_mb": json.Number("0")}},
		{name: "a body not JSON", method: http.MethodPatch, body: `{`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: notObjectBody},
		{name: "a body not an object", method: http.MethodPatch, body: `[1]`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: notObjectBody},
		{name: "a closed store", method: http.MethodPatch, body: `{"rate_limit":0}`, caller: callerAdmin, err: store.ErrClosed,
			wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`, wantPatch: map[string]any{"rate_limit": json.Number("0")}},
		{name: "a visitor reads", method: http.MethodGet, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a visitor patches", method: http.MethodPatch, body: `{"rate_limit":0}`, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a user who is not an administrator reads", method: http.MethodGet, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a user who is not an administrator patches", method: http.MethodPatch, body: `{"rate_limit":0}`, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a POST is refused", method: http.MethodPost, body: `{}`, caller: callerAdmin,
			wantStatus: http.StatusMethodNotAllowed, wantBody: `{"code":"method_not_allowed"}`, wantAllow: "GET, HEAD, PATCH"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSettings{values: settings.Default(), err: c.err}
			handler := setupSettingsAPI(t, &fakeSignIn{caller: c.caller}, fake)

			rec := serve(handler, setupRequest(t, c.method, "/api/settings", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, c.wantPatch, fake.patch)
			if c.wantAllow != "" {
				assert.Equal(t, c.wantAllow, rec.Header().Get("Allow"))
			}
		})
	}
}

func setupKeeperAPI(t *testing.T) (http.Handler, *memorySettings) {
	t.Helper()
	storage := &memorySettings{kept: map[string]string{}}
	keeper, err := settings.Open(t.Context(), storage, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return setupSettingsAPI(t, &fakeSignIn{caller: callerAdmin}, keeper), storage
}

func refusedProblems(t *testing.T, body []byte) []schema.Problem {
	t.Helper()
	var problem struct {
		Code   string `json:"code"`
		Params struct {
			Problems []schema.Problem `json:"problems"`
		} `json:"params"`
	}
	require.NoError(t, json.Unmarshal(body, &problem))
	assert.Equal(t, codeInvalid, problem.Code)
	return problem.Params.Problems
}

func Test_server_settings_keeper(t *testing.T) {
	handler, storage := setupKeeperAPI(t)

	rec := serve(handler, setupRequest(t, http.MethodPatch, "/api/settings", `{"max_file_mb":0,"nope":1}`, nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	problems := refusedProblems(t, rec.Body.Bytes())
	require.Len(t, problems, 2)
	assert.Equal(t, "max_file_mb", problems[0].Path)
	assert.Equal(t, "nope", problems[1].Path)
	assert.Empty(t, storage.kept)

	read := serve(handler, setupRequest(t, http.MethodGet, "/api/settings", "", nil))

	assert.Equal(t, http.StatusOK, read.Code)
	assert.JSONEq(t, settingsDocument, read.Body.String())
}

func Test_server_settings_keeperMapStyle(t *testing.T) {
	handler, storage := setupKeeperAPI(t)

	rec := serve(handler, setupRequest(t, http.MethodPatch, "/api/settings", `{"map_style":"http://a.test"}`, nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	problems := refusedProblems(t, rec.Body.Bytes())
	require.Len(t, problems, 1)
	assert.Equal(t, "map_style", problems[0].Path)
	assert.Equal(t, schema.CodePattern, problems[0].Code)
	assert.Empty(t, storage.kept)

	read := serve(handler, setupRequest(t, http.MethodGet, "/api/settings", "", nil))

	assert.Equal(t, http.StatusOK, read.Code)
	assert.JSONEq(t, settingsDocument, read.Body.String())
}

func Test_server_settingsPreview(t *testing.T) {
	const older = "20261220T030000Z-asked.zip"
	const newer = "20261221T030000Z-asked.zip"
	kept, err := settings.Open(t.Context(), &memorySettings{}, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	handler, _ := setupAPI(t, Config{
		Settings: kept,
		SignIn:   &fakeSignIn{caller: callerAdmin},
		Archives: &fakeArchives{listing: archives.Listing{Archives: []archives.Info{
			{Name: older, OnDisk: true, OnStorage: true},
			{Name: newer, OnDisk: true},
		}}},
	})

	preview := serve(handler, setupRequest(t, http.MethodPost, "/api/settings/retention", `{"archive_keep_others":1}`, nil))
	require.Equal(t, http.StatusOK, preview.Code)
	assert.JSONEq(t, `{"disk":["20261220T030000Z-asked.zip"],"storage":[],"storage_error":false}`, preview.Body.String())
	assert.Equal(t, 5, kept.Current().ArchiveKeepOthers)
}
