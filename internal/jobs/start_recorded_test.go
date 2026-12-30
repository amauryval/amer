package jobs

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

func setupCalled(t *testing.T, storage Storage) (*Scheduler, <-chan struct{}) {
	t.Helper()
	called := make(chan struct{}, 1)
	s := setupScheduler(t, storage, setupJob("a", 0, func(ctx context.Context, _ *Run) error {
		called <- struct{}{}
		<-ctx.Done()
		return ctx.Err()
	}))
	return s, called
}

func setupFinish(t *testing.T, storage Storage, result error) (*Scheduler, <-chan bool) {
	t.Helper()
	seen := make(chan bool, 1)
	s := setupScheduler(t, storage, setupJob("a", 0, func(ctx context.Context, _ *Run) error {
		seen <- Finish(ctx)
		<-ctx.Done()
		return result
	}))
	return s, seen
}

func Test_Scheduler_StartRecorded(t *testing.T) {
	errRecord := errors.New("the start cannot be recorded")
	cases := []struct {
		name        string
		job         string
		running     bool
		startErr    error
		wantErr     error
		wantRunning bool
		wantCalls   int
	}{
		{name: "a job not declared", job: "missing", wantErr: store.ErrNotFound},
		{name: "a run under way", job: "a", running: true, wantErr: ErrRunning, wantRunning: true, wantCalls: 1},
		{name: "a start not recorded", job: "a", startErr: errRecord, wantErr: errRecord},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s, called := setupCalled(t, &fakeStorage{startErr: c.startErr})
				if c.running {
					require.NoError(t, s.StartRecorded("a", store.StartedByAdministrator, nil))
				}
				assertErr(t, c.wantErr, s.StartRecorded(c.job, store.StartedByAdministrator, nil))
				synctest.Wait()
				assert.Len(t, called, c.wantCalls)
				assert.Equal(t, c.wantRunning, s.Running("a"))
				s.Stop(time.Minute)
			})
		})
	}

	t.Run("a scheduler stopped", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s, _ := setupCalled(t, &fakeStorage{})
			s.Stop(time.Minute)
			assertErr(t, store.ErrClosed, s.StartRecorded("a", store.StartedByAdministrator, nil))
		})
	})

	t.Run("returns while the run is blocked", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s, called := setupCalled(t, &fakeStorage{})
			require.NoError(t, s.StartRecorded("a", store.StartedByAdministrator, nil))
			synctest.Wait()
			assert.Len(t, called, 1)
			assert.True(t, s.Running("a"))
			s.Stop(time.Minute)
		})
	})

	t.Run("the run is called even if canceled at once", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			storage := &fakeStorage{}
			s, called := setupCalled(t, storage)
			require.NoError(t, s.StartRecorded("a", store.StartedByAdministrator, nil))
			require.NoError(t, s.Cancel("a"))
			synctest.Wait()
			assert.Len(t, called, 1)
			runs := keptRuns(t, storage)
			require.Len(t, runs, 1)
			assert.Equal(t, store.JobCanceled, runs[0].State)
			s.Stop(time.Minute)
		})
	})
}

func Test_Scheduler_Running(t *testing.T) {
	cases := []struct {
		name        string
		job         string
		start       bool
		run         func(context.Context, *Run) error
		wantRunning bool
	}{
		{name: "a job not declared", job: "missing", run: untilStopped},
		{name: "a job not started", job: "a", run: untilStopped},
		{name: "a run under way", job: "a", start: true, run: untilStopped, wantRunning: true},
		{name: "a run ended", job: "a", start: true, run: succeeds},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := setupScheduler(t, &fakeStorage{}, setupJob("a", 0, c.run))
				if c.start {
					require.NoError(t, s.Start("a", store.StartedByAdministrator))
				}
				synctest.Wait()
				assert.Equal(t, c.wantRunning, s.Running(c.job))
				s.Stop(time.Minute)
			})
		})
	}
}

func Test_Finish(t *testing.T) {
	errBoom := errors.New("the run's own failure")
	t.Run("a context of no run", func(t *testing.T) {
		assert.True(t, Finish(t.Context()))
	})
	t.Run("after a cancel", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s, seen := setupFinish(t, &fakeStorage{}, nil)
			require.NoError(t, s.Start("a", store.StartedByAdministrator))
			require.NoError(t, s.Cancel("a"))
			synctest.Wait()
			assert.False(t, <-seen)
			s.Stop(time.Minute)
		})
	})
	t.Run("during a stop", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			s, seen := setupFinish(t, &fakeStorage{}, nil)
			require.NoError(t, s.Start("a", store.StartedByAdministrator))
			s.Stop(time.Minute)
			assert.False(t, <-seen)
		})
	})
	cases := []struct {
		name      string
		result    error
		wantState store.JobState
		wantError string
	}{
		{name: "a run returning nil is done", wantState: store.JobDone},
		{name: "a run returning an error is failed", result: errBoom, wantState: store.JobFailed, wantError: errBoom.Error()},
	}
	for _, c := range cases {
		t.Run("once finished, "+c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				storage := &fakeStorage{}
				s, seen := setupFinish(t, storage, c.result)
				require.NoError(t, s.Start("a", store.StartedByAdministrator))
				synctest.Wait()
				assert.True(t, <-seen)
				assert.ErrorIs(t, s.Cancel("a"), ErrNotRunning)
				s.Stop(time.Minute)
				runs := keptRuns(t, storage)
				require.Len(t, runs, 1)
				assert.Equal(t, c.wantState, runs[0].State)
				assert.Equal(t, c.wantError, runs[0].Error)
			})
		})
	}
}
