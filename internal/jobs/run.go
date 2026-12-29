package jobs

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"
	"uuid"

	"github.com/amauryval/amer/internal/store"
)

type underWay struct {
	record    store.JobRecord // as started
	progress  Run
	canceling bool
	cancel    context.CancelFunc
}

// Start starts a job and returns at once, writing nothing on the caller's goroutine.
func (s *Scheduler) Start(name string, by store.JobStarter) error {
	return s.StartWith(name, by, nil)
}

// StartWith starts a job with run in place of its own, what a start asks of it being held there;
// nil keeps its own.
func (s *Scheduler) StartWith(name string, by store.JobStarter, run func(context.Context, *Run) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.find(name)
	if err != nil {
		return err
	}
	if e.under != nil {
		return ErrRunning
	}
	at := now()
	job := e.job
	if run != nil {
		job.Run = run
	}
	s.launch(e, job, by, at)
	e.next = e.schedule.Next(at, at)
	return nil
}

// Cancel asks the run under way of a job to stop.
func (s *Scheduler) Cancel(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.find(name)
	if err != nil {
		return err
	}
	if e.under == nil {
		return ErrNotRunning
	}
	e.under.canceling = true
	e.under.cancel()
	return nil
}

// find is the job of a name, while the scheduler is not stopped. The lock is held.
func (s *Scheduler) find(name string) (*entry, error) {
	if s.ctx.Err() != nil {
		return nil, store.ErrClosed
	}
	e, ok := s.entries[name]
	if !ok {
		return nil, store.ErrNotFound
	}
	return e, nil
}

// launch puts a run of the job under way. The lock is held.
func (s *Scheduler) launch(e *entry, job Job, by store.JobStarter, at time.Time) {
	ctx, cancel := context.WithCancel(s.ctx)
	under := &underWay{cancel: cancel, record: store.JobRecord{
		ID: uuid.NewV7().String(), Job: job.Name, StartedAt: at, StartedBy: by, State: store.JobRunning,
	}}
	ctx = context.WithValue(ctx, recordKey{}, under.record)
	e.under = under
	s.working.Go(func() {
		defer cancel()
		s.release(e, at, s.carry(ctx, job, under))
	})
}

type recordKey struct{}

// RecordOf is the run the context of a job belongs to, as it was started.
func RecordOf(ctx context.Context) store.JobRecord {
	record, _ := ctx.Value(recordKey{}).(store.JobRecord)
	return record
}

// carry records the start of a run, runs the job, then records how it ended.
func (s *Scheduler) carry(ctx context.Context, job Job, under *underWay) store.JobState {
	kept := context.WithoutCancel(s.ctx)
	if err := s.storage.StartJobRun(kept, under.record); err != nil {
		s.logger.Error("job not run: its start cannot be recorded", "job", job.Name, "error", err)
		return store.JobFailed
	}
	record := s.ended(under, s.call(ctx, job, &under.progress))
	if err := s.storage.EndJobRun(kept, record); err != nil {
		s.logger.Error("record the end of a job", "job", job.Name, "error", err)
	}
	return record.State
}

// release forgets the run under way; one that succeeded puts off the next.
func (s *Scheduler) release(e *entry, startedAt time.Time, state store.JobState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e.under = nil
	e.last = lastRun{startedAt: startedAt, succeeded: state == store.JobDone}
	if e.last.succeeded {
		e.next = later(e.next, e.schedule.AfterSuccess(startedAt))
	}
}

func (s *Scheduler) call(ctx context.Context, job Job, run *Run) (err error) {
	defer func() {
		if p := recover(); p != nil {
			s.logger.Error("job panicked", "job", job.Name, "panic", p, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return job.Run(ctx, run)
}

// ended is the record of a run whose job returned err.
func (s *Scheduler) ended(under *underWay, err error) store.JobRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	record := under.record
	under.progress.fill(&record)
	record.FinishedAt = now()
	switch {
	case under.canceling:
		record.State = store.JobCanceled
	case s.ctx.Err() != nil:
		record.State = store.JobInterrupted
	case err != nil:
		record.State, record.Error = store.JobFailed, err.Error()
		s.logger.Error("job failed", "job", record.Job, "error", err)
	default:
		record.State = store.JobDone
	}
	return record
}
