package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/store"
)

const (
	startMigration = "20260101-000000_start.sql"
	startText      = "CREATE TABLE items (id TEXT)"
	gatheredName   = "20260201-000000_gathered.sql"
)

type fakeMigrations struct {
	list      store.MigrationList
	texts     map[string]string
	from      string
	answer    string
	gatherErr error
}

func (m *fakeMigrations) ListMigrations(context.Context) (store.MigrationList, error) {
	return m.list, nil
}

func (m *fakeMigrations) MigrationText(_ context.Context, name string) (string, error) {
	text, ok := m.texts[name]
	if !ok {
		return "", store.ErrNotFound
	}
	return text, nil
}

func (m *fakeMigrations) GatherMigrations(_ context.Context, from string) (string, error) {
	m.from = from
	return m.answer, m.gatherErr
}

func setupMigrationsAPI(t *testing.T, signIn SignIn, migrations Migrations) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{SignIn: signIn, Migrations: migrations})
	return handler
}

func Test_server_migrations(t *testing.T) {
	applied := store.MigrationList{Given: true, Applied: []store.MigrationRecord{{
		Name:      startMigration,
		AppliedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Origin:    store.MigrationFromFile,
		Opened:    []string{"items"},
	}}}
	none := store.MigrationList{Applied: []store.MigrationRecord{}}
	cases := []struct {
		name       string
		method     string
		caller     auth.Caller
		list       store.MigrationList
		wantStatus int
		wantBody   string
		wantAllow  string
	}{
		{name: "the migrations read", method: http.MethodGet, caller: callerAdmin, list: applied,
			wantStatus: http.StatusOK, wantBody: `{"given":true,"written":false,"applied":[{"name":"20260101-000000_start.sql","applied_at":"2026-01-01T00:00:00Z","origin":"file","opened":["items"],"missing":false}]}`},
		{name: "no migration applied", method: http.MethodGet, caller: callerAdmin, list: none,
			wantStatus: http.StatusOK, wantBody: `{"given":false,"written":false,"applied":[]}`},
		{name: "a visitor reads", method: http.MethodGet, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a user who is not an administrator reads", method: http.MethodGet, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a POST is refused", method: http.MethodPost, caller: callerAdmin,
			wantStatus: http.StatusMethodNotAllowed, wantBody: `{"code":"method_not_allowed"}`, wantAllow: "GET, HEAD"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupMigrationsAPI(t, &fakeSignIn{caller: c.caller}, &fakeMigrations{list: c.list})

			rec := serve(handler, setupRequest(t, c.method, "/api/migrations", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			if c.wantAllow != "" {
				assert.Equal(t, c.wantAllow, rec.Header().Get("Allow"))
			}
		})
	}
}

func Test_server_migrationText(t *testing.T) {
	texts := map[string]string{startMigration: startText}
	cases := []struct {
		name        string
		method      string
		target      string
		caller      auth.Caller
		wantStatus  int
		wantBody    string
		wantHeaders map[string]string
		wantAllow   string
	}{
		{name: "the text of a migration", method: http.MethodGet, target: "/api/migrations/" + startMigration, caller: callerAdmin,
			wantStatus: http.StatusOK, wantBody: startText, wantHeaders: map[string]string{
				"Content-Type":        "text/plain; charset=utf-8",
				"Content-Disposition": "attachment; filename=" + startMigration,
				"Cache-Control":       "no-store",
			}},
		{name: "an unknown migration", method: http.MethodGet, target: "/api/migrations/missing.sql", caller: callerAdmin,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a visitor reads", method: http.MethodGet, target: "/api/migrations/" + startMigration, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a user who is not an administrator reads", method: http.MethodGet, target: "/api/migrations/" + startMigration, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
		{name: "a POST is refused", method: http.MethodPost, target: "/api/migrations/" + startMigration, caller: callerAdmin,
			wantStatus: http.StatusMethodNotAllowed, wantBody: `{"code":"method_not_allowed"}`, wantAllow: "GET, HEAD"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := setupMigrationsAPI(t, &fakeSignIn{caller: c.caller}, &fakeMigrations{texts: texts})

			rec := serve(handler, setupRequest(t, c.method, c.target, "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantBody, strings.TrimSpace(rec.Body.String()))
			for key, want := range c.wantHeaders {
				assert.Equal(t, want, rec.Header().Get(key))
			}
			if c.wantAllow != "" {
				assert.Equal(t, c.wantAllow, rec.Header().Get("Allow"))
			}
		})
	}
}

func Test_server_gatherMigrations(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		caller     auth.Caller
		answer     string
		gatherErr  error
		wantStatus int
		wantBody   string
		wantFrom   string
	}{
		{name: "the migrations gathered", body: `{"from":"` + startMigration + `"}`, caller: callerAdmin, answer: gatheredName,
			wantStatus: http.StatusOK, wantBody: `{"name":"20260201-000000_gathered.sql"}`, wantFrom: startMigration},
		{name: "from missing", body: `{}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"from","code":"required"}]}}`},
		{name: "from not a text", body: `{"from":1}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"from","code":"type","params":{"type":"string"}}]}}`},
		{name: "an unknown key", body: `{"from":"` + startMigration + `","z":1}`, caller: callerAdmin,
			wantStatus: http.StatusBadRequest, wantBody: `{"code":"invalid","params":{"problems":[{"path":"z","code":"unknown"}]}}`},
		{name: "the migrations not written", body: `{"from":"` + startMigration + `"}`, caller: callerAdmin, gatherErr: store.ErrNotWritable,
			wantStatus: http.StatusConflict, wantBody: `{"code":"not_writable"}`, wantFrom: startMigration},
		{name: "an unknown migration", body: `{"from":"missing.sql"}`, caller: callerAdmin, gatherErr: store.ErrNotFound,
			wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`, wantFrom: "missing.sql"},
		{name: "a visitor gathers", body: `{"from":"` + startMigration + `"}`, caller: callerVisitor,
			wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a user who is not an administrator gathers", body: `{"from":"` + startMigration + `"}`, caller: callerStranger,
			wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeMigrations{answer: c.answer, gatherErr: c.gatherErr}
			handler := setupMigrationsAPI(t, &fakeSignIn{caller: c.caller}, fake)

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/migrations/gather", c.body, nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.JSONEq(t, c.wantBody, rec.Body.String())
			assert.Equal(t, c.wantFrom, fake.from)
		})
	}
}
