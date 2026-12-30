package amer

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Job is a work of a project, run every so long (a minute at least), or each day at Daily, "15:04"
// in the server's local time; with neither, only when started. Its context asks it to stop.
type Job struct {
	Name  string
	Every time.Duration
	Daily string
	Run   func(context.Context, *JobRun) error
}

// JobRun is the run under way of a job: Tell says its step and progress, a total of 0 being unknown.
type JobRun = jobs.Run

// ErrJobRunning is a start asked of a job already running.
var ErrJobRunning = jobs.ErrRunning

// Job declares a job; a fault is returned by Run and GenerateTypeScript.
func (a *App) Job(job Job) {
	a.register("job "+job.Name, func() error {
		_, added := a.jobs[job.Name]
		switch {
		case !schema.IsFunctionName(job.Name):
			return fmt.Errorf("job %q: invalid name", job.Name)
		case job.Run == nil:
			return fmt.Errorf("job %q: no Run", job.Name)
		case added:
			return fmt.Errorf("job %q: added twice", job.Name)
		}
		if _, err := jobs.NewSchedule(job.Every, job.Daily); err != nil {
			return fmt.Errorf("job %q: %w", job.Name, err)
		}
		a.jobs[job.Name] = jobs.Job{Name: job.Name, Every: job.Every, Daily: job.Daily, Run: job.Run}
		return nil
	})
}

// StartJob starts a job without waiting for it, so that a hook or a write may call it. It returns
// ErrClosed while the instance is not running, ErrJobRunning, or ErrNotFound for an unknown name.
func (a *App) StartJob(name string) error {
	scheduler := a.scheduler.Load()
	if scheduler == nil {
		return ErrClosed
	}
	// Those of Amer are the administrator's alone.
	if jobs.Reserved(name) {
		return ErrNotFound
	}
	return scheduler.Start(name, store.StartedByProject)
}

// keepJobs runs the jobs of the project and those of Amer from now on.
func (a *App) keepJobs(ctx context.Context, storage *store.Store, own map[string]jobs.Job) (*jobs.Scheduler, error) {
	declared := maps.Clone(own)
	// Started by a copy alone, which gives it what to copy.
	declared[jobs.TableJob] = jobs.Job{Name: jobs.TableJob}
	maps.Copy(declared, a.jobs)
	scheduler, err := jobs.Open(ctx, storage, declared, a.options.Logger)
	if err != nil {
		return nil, fmt.Errorf("open the jobs: %w", err)
	}
	a.scheduler.Store(scheduler)
	scheduler.Schedule()
	return scheduler, nil
}
