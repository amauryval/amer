package api

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

func Test_server_unpinArchive(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "unpinned", wantStatus: http.StatusNoContent},
		{name: "unknown name", err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeArchives{err: c.err}
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{}, Archives: fake})

			rec := serve(handler, setupRequest(t, http.MethodDelete, "/api/archives/a/pin", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, "a", fake.name)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_removeArchive(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "removed", wantStatus: http.StatusNoContent},
		{name: "pinned", err: archives.ErrPinned, wantStatus: http.StatusConflict, wantBody: `{"code":"pinned"}`},
		{name: "unknown name", err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeArchives{err: c.err}
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{}, Archives: fake})

			rec := serve(handler, setupRequest(t, http.MethodDelete, "/api/archives/a", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, "a", fake.name)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_restoreArchive(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		restoreErr error
		wantCalls  int
		wantStatus int
		wantBody   string
	}{
		{name: "asked", wantCalls: 2, wantStatus: http.StatusNoContent},
		{name: "unknown name", err: store.ErrNotFound, wantCalls: 1, wantStatus: http.StatusNotFound,
			wantBody: `{"code":"not_found"}`},
		{name: "a run under way", restoreErr: jobs.ErrRunning, wantCalls: 2, wantStatus: http.StatusConflict,
			wantBody: `{"code":"running"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeArchives{err: c.err, restoreErr: c.restoreErr}
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{}, Archives: fake})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/archives/a/restore", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantCalls, fake.calls)
			assert.Equal(t, "a", fake.name)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_cancelArchiveJobs(t *testing.T) {
	cases := []struct {
		name       string
		job        string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "the archive, stopped", job: jobs.ArchiveJob, wantStatus: http.StatusNoContent},
		{name: "the restore, none under way", job: jobs.RestoreJob, err: jobs.ErrNotRunning,
			wantStatus: http.StatusConflict, wantBody: `{"code":"not_running"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{err: c.err}, Archives: &fakeArchives{}})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/jobs/"+c.job+"/cancel", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_archivesAccess(t *testing.T) {
	routes := []struct {
		method string
		target string
	}{
		{method: http.MethodGet, target: "/api/archives"},
		{method: http.MethodPost, target: "/api/archives"},
		{method: http.MethodGet, target: "/api/archives/a/content"},
		{method: http.MethodPut, target: "/api/archives/a/pin"},
		{method: http.MethodDelete, target: "/api/archives/a/pin"},
		{method: http.MethodDelete, target: "/api/archives/a"},
		{method: http.MethodPost, target: "/api/archives/a/restore"},
		{method: http.MethodPost, target: "/api/jobs/" + jobs.ArchiveJob + "/start"},
		{method: http.MethodPost, target: "/api/jobs/" + jobs.RestoreJob + "/start"},
	}
	cases := []struct {
		name       string
		caller     auth.Caller
		wantStatus int
		wantBody   string
	}{
		{name: "a visitor is asked to sign in", caller: callerVisitor, wantStatus: http.StatusUnauthorized, wantBody: `{"code":"unauthenticated"}`},
		{name: "a user who is not the administrator is forbidden", caller: callerStranger, wantStatus: http.StatusForbidden, wantBody: `{"code":"forbidden"}`},
	}
	for _, route := range routes {
		for _, c := range cases {
			t.Run(route.method+" "+route.target+" "+c.name, func(t *testing.T) {
				fakeArchive := &fakeArchives{}
				fakeJob := &fakeJobs{}
				handler, _ := setupAPI(t, Config{Jobs: fakeJob, Archives: fakeArchive, SignIn: &fakeSignIn{caller: c.caller}})

				rec := serve(handler, setupRequest(t, route.method, route.target, "", nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.JSONEq(t, c.wantBody, rec.Body.String())
				assert.Zero(t, fakeArchive.calls)
				assert.Empty(t, fakeJob.started)
			})
		}
	}
}
