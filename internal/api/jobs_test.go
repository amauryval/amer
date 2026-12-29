package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

var (
	jobsStart = time.Date(2026, time.January, 10, 8, 0, 0, 0, time.UTC)
	jobsDaily = time.Date(2026, time.January, 11, 3, 0, 0, 0, time.UTC)
)

type fakeJobs struct {
	states    []jobs.State
	err       error
	started   string
	startedBy store.JobStarter
}

func (f *fakeJobs) List(context.Context) ([]jobs.State, error) {
	return f.states, nil
}

func (f *fakeJobs) Start(name string, by store.JobStarter) error {
	f.started, f.startedBy = name, by
	return f.err
}

func (f *fakeJobs) Cancel(string) error {
	return f.err
}

func Test_server_listJobs(t *testing.T) {
	cases := []struct {
		name     string
		states   []jobs.State
		wantJSON string
	}{
		{name: "no job declared", wantJSON: `{"jobs":[]}`},
		{
			name:     "a period, never run",
			states:   []jobs.State{{Name: "a", Every: time.Hour, Next: jobsStart}},
			wantJSON: `{"jobs":[{"name":"a","schedule":{"every_seconds":3600},"next_at":"2026-01-10T08:00:00.000Z","running":null,"runs":[]}]}`,
		},
		{
			name: "a daily hour, running and canceling, a run ended",
			states: []jobs.State{{
				Name: "b", Daily: "03:00", Next: jobsDaily, Canceling: true,
				Running: &store.JobRecord{ID: "r1", Job: "b", StartedAt: jobsStart, StartedBy: store.StartedByAdministrator,
					State: store.JobRunning, Step: "copying", Done: 2, Total: 5},
				Runs: []store.JobRecord{{ID: "b0", Job: "b", StartedAt: jobsStart.Add(-24 * time.Hour),
					FinishedAt: jobsStart.Add(-23 * time.Hour), StartedBy: store.StartedBySchedule, State: store.JobDone}},
			}},
			wantJSON: `{"jobs":[{"name":"b","schedule":{"daily":"03:00"},"next_at":"2026-01-11T03:00:00.000Z",
				"running":{"id":"r1","started_at":"2026-01-10T08:00:00.000Z","finished_at":null,"started_by":"administrator",
				"state":"running","step":"copying","done":2,"total":5,"error":"","canceling":true},
				"runs":[{"id":"b0","started_at":"2026-01-09T08:00:00.000Z","finished_at":"2026-01-09T09:00:00.000Z",
				"started_by":"schedule","state":"done","step":"","done":0,"total":0,"error":"","canceling":false}]}]}`,
		},
		{
			name:     "a daily hour every 7 days",
			states:   []jobs.State{{Name: "d", Daily: "03:00", Days: 7, Next: jobsDaily}},
			wantJSON: `{"jobs":[{"name":"d","schedule":{"daily":"03:00","days":7},"next_at":"2026-01-11T03:00:00.000Z","running":null,"runs":[]}]}`,
		},
		{
			name:     "a daily hour every day given as 1",
			states:   []jobs.State{{Name: "e", Daily: "03:00", Days: 1, Next: jobsDaily}},
			wantJSON: `{"jobs":[{"name":"e","schedule":{"daily":"03:00"},"next_at":"2026-01-11T03:00:00.000Z","running":null,"runs":[]}]}`,
		},
		{
			name: "no schedule, a run failed",
			states: []jobs.State{{Name: "c", Runs: []store.JobRecord{{ID: "c1", Job: "c", StartedAt: jobsStart,
				FinishedAt: jobsStart.Add(time.Minute), StartedBy: store.StartedByProject, State: store.JobFailed, Error: "disk full"}}}},
			wantJSON: `{"jobs":[{"name":"c","schedule":null,"next_at":null,"running":null,"runs":[{"id":"c1",` +
				`"started_at":"2026-01-10T08:00:00.000Z","finished_at":"2026-01-10T08:01:00.000Z","started_by":"project",` +
				`"state":"failed","step":"","done":0,"total":0,"error":"disk full","canceling":false}]}]}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{states: c.states}})

			rec := serve(handler, setupRequest(t, http.MethodGet, "/api/jobs", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.JSONEq(t, c.wantJSON, rec.Body.String())
		})
	}
}

func Test_server_jobAction(t *testing.T) {
	routes := []struct {
		name   string
		target string
	}{
		{name: "start", target: "/api/jobs/a/start"},
		{name: "cancel", target: "/api/jobs/a/cancel"},
	}
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "done", wantStatus: http.StatusNoContent},
		{name: "unknown name", err: store.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "a run under way", err: jobs.ErrRunning, wantStatus: http.StatusConflict, wantBody: `{"code":"running"}`},
		{name: "no run under way", err: jobs.ErrNotRunning, wantStatus: http.StatusConflict, wantBody: `{"code":"not_running"}`},
		{name: "the store closed", err: store.ErrClosed, wantStatus: http.StatusServiceUnavailable, wantBody: `{"code":"unavailable"}`},
	}
	for _, route := range routes {
		for _, c := range cases {
			t.Run(route.name+" "+c.name, func(t *testing.T) {
				handler, _ := setupAPI(t, Config{Jobs: &fakeJobs{err: c.err}})

				rec := serve(handler, setupRequest(t, http.MethodPost, route.target, "", nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				if c.wantBody != "" {
					assert.JSONEq(t, c.wantBody, rec.Body.String())
				}
			})
		}
	}
}

func Test_server_startJob(t *testing.T) {
	cases := []struct {
		name        string
		job         string
		wantStatus  int
		wantBody    string
		wantStarted string
	}{
		{name: "a declared job", job: "a", wantStatus: http.StatusNoContent, wantStarted: "a"},
		{name: "the archive of Amer", job: jobs.ArchiveJob, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
		{name: "the restore of Amer", job: jobs.RestoreJob, wantStatus: http.StatusNotFound, wantBody: `{"code":"not_found"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeJobs{}
			handler, _ := setupAPI(t, Config{Jobs: fake})

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/jobs/"+c.job+"/start", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantStarted, fake.started)
			if c.wantStarted != "" {
				assert.Equal(t, store.StartedByAdministrator, fake.startedBy)
			}
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_jobsAccess(t *testing.T) {
	routes := []struct {
		method string
		target string
	}{
		{method: http.MethodGet, target: "/api/jobs"},
		{method: http.MethodPost, target: "/api/jobs/a/start"},
		{method: http.MethodPost, target: "/api/jobs/a/cancel"},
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
				fake := &fakeJobs{}
				handler, _ := setupAPI(t, Config{Jobs: fake, SignIn: &fakeSignIn{caller: c.caller}})

				rec := serve(handler, setupRequest(t, route.method, route.target, "", nil))

				assert.Equal(t, c.wantStatus, rec.Code)
				assert.JSONEq(t, c.wantBody, rec.Body.String())
				assert.Empty(t, fake.started)
			})
		}
	}
}
