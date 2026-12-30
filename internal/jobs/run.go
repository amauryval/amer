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
	finishing bool // whether it can no longer be stopped
	cancel    context.CancelFunc
	recorded  chan error // told once whether the start is recorded
}

// Start starts a job and returns at once, writing nothing on the caller's goroutine.
func (s *Scheduler) Start(name string, by store.JobStarter) error {
	return s.StartWith(name, by, nil)
}

// StartWith starts a job with run in place of its own, what a start asks of it being held there;
// nil keeps its own.
func (s *Scheduler) StartWith(name string, by store.JobStarter, run func(context.Context, *Run) error) error {
	_, err := s.begin(name, by, run)
	return err
}

// StartRecorded is StartWith returning once the start of the run is recorded, run being then sure to
// be called; a start that cannot be recorded is its error.
func (s *Scheduler) StartRecorded(name string, by store.JobStarter, run func(context.Context, *Run) error) error {
	under, err := s.begin(name, by, run)
	if err != nil {
		return err
	}
	return <-under.recorded
}

func (s *Scheduler) begin(name string, by store.JobStarter,
	run func(context.Context, *Run) error) (*underWay, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.find(name)
	if err != nil {
		return nil, err
	}
	if e.under != nil {
		return nil, ErrRunning
	}
	at := now()
	job := e.job
	if run != nil {
		job.Run = run
	}
	under := s.launch(e, job, by, at)
	e.next = e.schedule.Next(at, at)
	return under, nil
}

// Running reports whether a run of the job is under way.
func (s *Scheduler) Running(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[name]
	return ok && e.under != nil
}

// Cancel asks the run under way of a job to stop.
func (s *Scheduler) Cancel(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.find(name)
	if err != nil {
		return err
	}
	if e.under == nil || e.under.finishing {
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
func (s *Scheduler) launch(e *entry, job Job, by store.JobStarter, at time.Time) *underWay {
	ctx, cancel := context.WithCancel(s.ctx)
	under := &underWay{cancel: cancel, recorded: make(chan error, 1), record: store.JobRecord{
		ID: uuid.NewV7().String(), Job: job.Name, StartedAt: at, StartedBy: by, State: store.JobRunning,
	}}
	ctx = context.WithValue(ctx, recordKey{}, under.record)
	ctx = context.WithValue(ctx, finishKey{}, func() bool { return s.finish(under) })
	e.under = under
	s.working.Go(func() {
		defer cancel()
		s.release(e, at, s.carry(ctx, job, under))
	})
	return under
}

type recordKey struct{}

// RecordOf is the run the context of a job belongs to, as it was started.
func RecordOf(ctx context.Context) store.JobRecord {
	record, _ := ctx.Value(recordKey{}).(store.JobRecord)
	return record
}

type finishKey struct{}

// Finish says the run of ctx is about to keep its work: from then on no cancel nor stop changes how
// it ended. It is false when one was already asked, the work being then to give up.
func Finish(ctx context.Context) bool {
	finish, ofRun := ctx.Value(finishKey{}).(func() bool)
	return !ofRun || finish()
}

func (s *Scheduler) finish(under *underWay) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	under.finishing = !under.canceling && s.ctx.Err() == nil
	return under.finishing
}

// carry records the start of a run, runs the job, then records how it ended.
func (s *Scheduler) carry(ctx context.Context, job Job, under *underWay) store.JobState {
	kept := context.WithoutCancel(s.ctx)
	err := s.storage.StartJobRun(kept, under.record)
	under.recorded <- err
	if err != nil {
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
	case s.ctx.Err() != nil && !under.finishing:
		record.State = store.JobInterrupted
	case err != nil:
		record.State, record.Error = store.JobFailed, err.Error()
		s.logger.Error("job failed", "job", record.Job, "error", err)
	default:
		record.State = store.JobDone
	}
	return record
}
