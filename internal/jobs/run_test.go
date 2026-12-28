package jobs

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

func assertErr(t *testing.T, want, got error) {
	t.Helper()
	if want == nil {
		assert.NoError(t, got)
		return
	}
	assert.ErrorIs(t, got, want)
}

func recordedStates(runs []store.JobRecord) []store.JobState {
	var states []store.JobState
	for _, run := range runs {
		states = append(states, run.State)
	}
	return states
}

func Test_Scheduler_Start(t *testing.T) {
	cases := []struct {
		name    string
		job     string
		running bool
		stopped bool
		wantErr error
	}{
		{name: "a job not declared", job: "missing", wantErr: store.ErrNotFound},
		{name: "a run under way", job: "a", running: true, wantErr: ErrRunning},
		{name: "a stopped scheduler", job: "a", stopped: true, wantErr: store.ErrClosed},
		{name: "a declared job", job: "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := setupScheduler(t, &fakeStorage{}, setupJob("a", 0, untilStopped))
				if c.running {
					require.NoError(t, s.Start("a", store.StartedByAdministrator))
					synctest.Wait()
				}
				if c.stopped {
					s.Stop(time.Minute)
				}

				assertErr(t, c.wantErr, s.Start(c.job, store.StartedByAdministrator))
				s.Stop(time.Minute)
			})
		})
	}
}

func Test_Scheduler_Start_ended(t *testing.T) {
	cases := []struct {
		name      string
		run       func(context.Context, *Run) error
		wantState store.JobState
		wantError string
	}{
		{name: "a run returning nothing is done", run: func(context.Context, *Run) error { return nil }, wantState: store.JobDone},
		{name: "a run returning an error is failed with it", run: func(context.Context, *Run) error { return errors.New("disk full") }, wantState: store.JobFailed, wantError: "disk full"},
		{name: "a run panicking is failed with the panic", run: func(context.Context, *Run) error { panic("boom") }, wantState: store.JobFailed, wantError: "panic: boom"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				storage := &fakeStorage{}
				s := setupScheduler(t, storage, setupJob("a", 0, c.run))
				require.NoError(t, s.Start("a", store.StartedByAdministrator))
				synctest.Wait()

				runs := keptRuns(t, storage)
				require.Len(t, runs, 1)
				assert.Equal(t, c.wantState, runs[0].State)
				assert.Equal(t, c.wantError, runs[0].Error)
				s.Stop(time.Minute)
			})
		})
	}
}

func Test_Scheduler_Start_panicKeepsOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := setupScheduler(t, &fakeStorage{},
			setupJob("a", 0, func(context.Context, *Run) error { panic("boom") }),
			setupJob("b", 0, func(context.Context, *Run) error { return nil }))
		require.NoError(t, s.Start("a", store.StartedByAdministrator))
		require.NoError(t, s.Start("b", store.StartedByAdministrator))
		synctest.Wait()

		states := listed(t, s)
		require.Len(t, states, 2)
		require.Len(t, states[0].Runs, 1)
		require.Len(t, states[1].Runs, 1)
		assert.Equal(t, store.JobFailed, states[0].Runs[0].State)
		assert.Equal(t, store.JobDone, states[1].Runs[0].State)
		s.Stop(time.Minute)
	})
}

func Test_Scheduler_Start_unrecorded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs atomic.Int32
		storage := &fakeStorage{startErr: errors.New("disk full")}
		s := setupScheduler(t, storage, setupJob("a", 0, func(context.Context, *Run) error {
			runs.Add(1)
			return nil
		}))
		require.NoError(t, s.Start("a", store.StartedByAdministrator))
		synctest.Wait()

		assert.Zero(t, runs.Load())
		assert.Empty(t, keptRuns(t, storage))
		s.Stop(time.Minute)
	})
}

func Test_Scheduler_Cancel(t *testing.T) {
	cases := []struct {
		name       string
		running    bool
		wantErr    error
		wantStates []store.JobState
	}{
		{name: "no run under way", wantErr: ErrNotRunning},
		{name: "a run under way is canceled whatever it returns", running: true, wantStates: []store.JobState{store.JobCanceled}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				storage := &fakeStorage{}
				s := setupScheduler(t, storage, setupJob("a", 0, func(ctx context.Context, _ *Run) error {
					<-ctx.Done()
					return errors.New("stopped by a fault")
				}))
				if c.running {
					require.NoError(t, s.Start("a", store.StartedByAdministrator))
					synctest.Wait()
				}

				assertErr(t, c.wantErr, s.Cancel("a"))
				synctest.Wait()

				runs := keptRuns(t, storage)
				assert.Equal(t, c.wantStates, recordedStates(runs))
				for _, run := range runs {
					assert.Empty(t, run.Error)
				}
				s.Stop(time.Minute)
			})
		})
	}
}
