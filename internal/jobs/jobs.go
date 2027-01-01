// Package jobs runs the jobs a project declares: when they are due, the run of each under way and
// the runs kept.
package jobs

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/store"
)

// The refusals of a start and of a cancel.
var (
	ErrRunning    = errors.New("job already running")
	ErrNotRunning = errors.New("job not running")
)

// Amer's own jobs, under a prefix a project's job cannot take.
const (
	ArchiveJob = reservedPrefix + "archive"
	RestoreJob = reservedPrefix + "restore"
	TableJob   = reservedPrefix + "table"

	reservedPrefix = "_"
)

// Reserved reports whether the name is that of a job of Amer.
func Reserved(name string) bool {
	return strings.HasPrefix(name, reservedPrefix)
}

// Job is one declared job.
type Job struct {
	Name  string
	Every time.Duration
	Daily string
	// Days are those from a run of Daily that succeeded to the next, 0 being each day.
	Days int
	Run  func(context.Context, *Run) error
}

func (j Job) schedule() (Schedule, error) {
	schedule, err := NewSchedule(j.Every, j.Daily)
	return schedule.EveryDays(j.Days), err
}

// Run is what the job under way tells of itself.
type Run struct {
	mu          sync.Mutex
	step        string
	summary     string
	done, total int64
}

// Tell says the step under way and how far it is, a total of 0 being unknown.
func (r *Run) Tell(step string, done, total int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.step, r.done, r.total = step, done, total
}

// Summarize records a short result for administrators. Calling it again replaces the previous summary.
func (r *Run) Summarize(summary string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.summary = strings.TrimSpace(summary)
}

func (r *Run) fill(record *store.JobRecord) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record.Step, record.Done, record.Total, record.Summary = r.step, r.done, r.total, r.summary
}
