package jobs

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/amauryval/amer/internal/store"
)

// State is one declared job: when it runs, its run under way and the ones kept.
type State struct {
	Name  string
	Every time.Duration
	Daily string
	Days  int
	// Next is zero for a job that never runs by itself.
	Next      time.Time
	Running   *store.JobRecord // nil while it does not run
	Canceling bool
	Runs      []store.JobRecord // the ended ones, latest first
}

// List tells the declared jobs, by name.
func (s *Scheduler) List(ctx context.Context) ([]State, error) {
	// The memory is read first: a run it no longer holds is already written.
	states := s.declared()
	runs, err := s.storage.JobRuns(ctx)
	if err != nil {
		return nil, err
	}
	for i := range states {
		for _, run := range runs {
			underWay := states[i].Running != nil && states[i].Running.ID == run.ID
			if run.Job == states[i].Name && run.State != store.JobRunning && !underWay {
				states[i].Runs = append(states[i].Runs, run)
			}
		}
	}
	return states, nil
}

func (s *Scheduler) declared() []State {
	s.mu.Lock()
	defer s.mu.Unlock()
	states := make([]State, 0, len(s.entries))
	for _, name := range slices.Sorted(maps.Keys(s.entries)) {
		e := s.entries[name]
		state := State{Name: name, Every: e.job.Every, Daily: e.job.Daily, Days: e.job.Days, Next: e.next}
		if e.under != nil {
			running := e.under.record
			e.under.progress.fill(&running)
			state.Running, state.Canceling = &running, e.under.canceling
		}
		states = append(states, state)
	}
	return states
}
