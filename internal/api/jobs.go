package api

import (
	"context"
	"net/http"
	"time"

	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

// Jobs tells, starts and cancels the jobs of the project.
type Jobs interface {
	List(ctx context.Context) ([]jobs.State, error)
	Start(name string, by store.JobStarter) error
	Cancel(name string) error
}

// JobsInfo is the jobs of the project, by name.
type JobsInfo struct {
	Jobs []JobInfo `json:"jobs"`
}

// JobInfo is one job, its run under way and the ended ones, latest first.
type JobInfo struct {
	Name     string       `json:"name"`
	Schedule *JobSchedule `json:"schedule"`
	NextAt   *string      `json:"next_at"`
	Running  *JobRunInfo  `json:"running"`
	Runs     []JobRunInfo `json:"runs"`
}

// JobSchedule is when a job runs by itself: a period, or an hour of each day or of every so many.
type JobSchedule struct {
	EverySeconds int64  `json:"every_seconds,omitempty"`
	Daily        string `json:"daily,omitempty"`
	Days         int    `json:"days,omitempty"` // those between two runs at Daily, when more than one
}

// JobRunInfo is one run of a job.
type JobRunInfo struct {
	ID         string           `json:"id"`
	StartedAt  string           `json:"started_at"`
	FinishedAt *string          `json:"finished_at"`
	StartedBy  store.JobStarter `json:"started_by"`
	State      store.JobState   `json:"state"`
	Step       string           `json:"step"`
	Done       int64            `json:"done"`
	Total      int64            `json:"total"`
	Error      string           `json:"error"`
	Summary    string           `json:"summary,omitempty"`
	Canceling  bool             `json:"canceling"`
}

func (s *server) jobRoutes() []Route {
	get, post := http.MethodGet, http.MethodPost
	return []Route{
		{Method: get, Pattern: "/api/jobs", Access: AccessAdmin, handle: s.listJobs},
		{Method: post, Pattern: "/api/jobs/{name}/start", Access: AccessAdmin, handle: s.startJob},
		{Method: post, Pattern: "/api/jobs/{name}/cancel", Access: AccessAdmin, handle: s.cancelJob},
	}
}

// listJobs serves the jobs of the project and their runs.
//
//	@Summary	The jobs of the project and their runs
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	JobsInfo
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/jobs [get]
func (s *server) listJobs(w http.ResponseWriter, r *http.Request) {
	states, err := s.jobs.List(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	info := JobsInfo{Jobs: make([]JobInfo, 0, len(states))}
	for _, state := range states {
		info.Jobs = append(info.Jobs, jobInfo(state))
	}
	s.writeJSON(w, r, http.StatusOK, info)
}

// startJob starts a job, without waiting for it.
//
//	@Summary	Start a job
//	@Tags		amer
//	@Param		name	path	string	true	"Job name"
//	@Produce	json
//	@Success	204
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/jobs/{name}/start [post]
func (s *server) startJob(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	// Those of Amer are started by the routes of what they do.
	if jobs.Reserved(name) {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	s.answerJob(w, r, s.jobs.Start(name, store.StartedByAdministrator))
}

// cancelJob asks the run under way of a job to stop.
//
//	@Summary	Cancel the run of a job
//	@Tags		amer
//	@Param		name	path	string	true	"Job name"
//	@Produce	json
//	@Success	204
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/jobs/{name}/cancel [post]
func (s *server) cancelJob(w http.ResponseWriter, r *http.Request) {
	s.answerJob(w, r, s.jobs.Cancel(r.PathValue("name")))
}

func (s *server) answerJob(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// jobSchedule is nil for a job that never runs by itself.
func jobSchedule(state jobs.State) *JobSchedule {
	if state.Every == 0 && state.Daily == "" {
		return nil
	}
	schedule := &JobSchedule{EverySeconds: int64(state.Every / time.Second), Daily: state.Daily}
	if state.Days > 1 {
		schedule.Days = state.Days
	}
	return schedule
}

func jobInfo(state jobs.State) JobInfo {
	info := JobInfo{Name: state.Name, NextAt: instant(state.Next), Runs: make([]JobRunInfo, 0, len(state.Runs))}
	info.Schedule = jobSchedule(state)
	if state.Running != nil {
		running := jobRunInfo(*state.Running)
		running.Canceling = state.Canceling
		info.Running = &running
	}
	for _, run := range state.Runs {
		info.Runs = append(info.Runs, jobRunInfo(run))
	}
	return info
}

func jobRunInfo(run store.JobRecord) JobRunInfo {
	return JobRunInfo{
		ID: run.ID, StartedAt: run.StartedAt.UTC().Format(store.InstantLayout), FinishedAt: instant(run.FinishedAt),
		StartedBy: run.StartedBy, State: run.State, Step: run.Step, Done: run.Done, Total: run.Total, Error: run.Error, Summary: run.Summary,
	}
}

// instant writes a time as the records do, nil for none.
func instant(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	written := t.UTC().Format(store.InstantLayout)
	return &written
}
