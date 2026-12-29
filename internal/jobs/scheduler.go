package jobs

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/store"
)

// maxSleep bounds a wait, so that a change of the server's clock is seen.
const maxSleep = time.Minute

// Storage is where the runs are kept.
type Storage interface {
	InterruptJobRuns(ctx context.Context) error
	JobRuns(ctx context.Context) ([]store.JobRecord, error)
	StartJobRun(ctx context.Context, run store.JobRecord) error
	EndJobRun(ctx context.Context, run store.JobRecord) error
}

// Scheduler starts the declared jobs, each running once at a time, until it is stopped.
type Scheduler struct {
	storage Storage
	logger  *slog.Logger
	ctx     context.Context
	cancel  context.CancelFunc
	working sync.WaitGroup
	changed chan struct{} // a job is due at another time

	mu      sync.Mutex
	entries map[string]*entry
}

type entry struct {
	job      Job
	schedule Schedule
	next     time.Time
	last     lastRun
	under    *underWay // nil while the job does not run
}

// lastRun is the latest run ended of a job, the zero value when it never ran.
type lastRun struct {
	startedAt time.Time
	succeeded bool
}

// due is when the job is due from a start, never sooner than its last success allows.
func (e *entry) due(start, at time.Time) time.Time {
	next := e.schedule.Next(start, at)
	if e.last.succeeded {
		next = later(next, e.schedule.AfterSuccess(e.last.startedAt))
	}
	return next
}

// Open says interrupted the runs left running and reads when each job is due. The jobs are asked
// to stop when ctx is done.
func Open(ctx context.Context, storage Storage, declared map[string]Job, logger *slog.Logger) (*Scheduler, error) {
	if err := storage.InterruptJobRuns(ctx); err != nil {
		return nil, err
	}
	runs, err := storage.JobRuns(ctx)
	if err != nil {
		return nil, err
	}
	lasts := lastRuns(runs)
	s := &Scheduler{storage: storage, logger: logger, entries: map[string]*entry{},
		changed: make(chan struct{}, 1)}
	s.ctx, s.cancel = context.WithCancel(ctx)
	for name, job := range declared {
		schedule, err := job.schedule()
		if err != nil {
			s.cancel()
			return nil, err
		}
		e := &entry{job: job, schedule: schedule, last: lasts[name]}
		e.next = e.due(e.last.startedAt, now())
		s.entries[name] = e
	}
	return s, nil
}

// lastRuns is the latest of each job, the runs being given latest first.
func lastRuns(runs []store.JobRecord) map[string]lastRun {
	lasts := map[string]lastRun{}
	for _, run := range runs {
		if _, seen := lasts[run.Job]; !seen {
			lasts[run.Job] = lastRun{startedAt: run.StartedAt, succeeded: run.State == store.JobDone}
		}
	}
	return lasts
}

// Schedule starts the jobs when they are due, the ones missed at once.
func (s *Scheduler) Schedule() {
	s.working.Go(func() {
		for {
			wait := s.startDue()
			select {
			case <-s.ctx.Done():
				return
			case <-time.After(wait):
			case <-s.changed:
			}
		}
	})
}

// startDue starts what is due, skipping a job under way, and returns how long to wait.
func (s *Scheduler) startDue() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	wait, at := maxSleep, now()
	for _, e := range s.entries {
		if s.ctx.Err() != nil || e.next.IsZero() {
			continue
		}
		if !at.Before(e.next) {
			due := e.next
			if e.under == nil {
				s.launch(e, e.job, store.StartedBySchedule, at)
			}
			e.next = e.schedule.Next(later(at, due), at)
		}
		wait = min(wait, e.next.Sub(at))
	}
	return wait
}

// Reschedule changes the hour of a job and the days between its runs. It is next due when the hour
// comes, not before what its last success allows.
func (s *Scheduler) Reschedule(name, daily string, days int) error {
	schedule, err := NewSchedule(0, daily)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.find(name)
	if err != nil || e.job.Daily == daily && e.job.Days == days {
		return err
	}
	e.job.Daily, e.job.Days, e.schedule = daily, days, schedule.EveryDays(days)
	e.next = e.due(time.Time{}, now())
	select {
	case s.changed <- struct{}{}:
	default:
	}
	return nil
}

// Stop asks every job to stop and waits for them, no longer than timeout.
func (s *Scheduler) Stop(timeout time.Duration) {
	s.mu.Lock()
	s.cancel()
	s.mu.Unlock()
	stopped := make(chan struct{})
	go func() {
		s.working.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(timeout):
		s.logger.Error("jobs still running after the stop", "jobs", s.runningNames())
	}
}

func (s *Scheduler) runningNames() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var names []string
	for _, name := range slices.Sorted(maps.Keys(s.entries)) {
		if s.entries[name].under != nil {
			names = append(names, name)
		}
	}
	return names
}

// now is the wall clock, which the hour of a daily job follows.
func now() time.Time {
	return time.Now().Round(0)
}
