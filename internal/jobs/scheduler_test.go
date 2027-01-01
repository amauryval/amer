package jobs

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

type fakeStorage struct {
	mu       sync.Mutex
	runs     []store.JobRecord
	startErr error
}

func (f *fakeStorage) InterruptJobRuns(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.runs {
		if f.runs[i].State == store.JobRunning {
			f.runs[i].State = store.JobInterrupted
		}
	}
	return nil
}

func (f *fakeStorage) JobRuns(context.Context) ([]store.JobRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	runs := make([]store.JobRecord, 0, len(f.runs))
	for i := len(f.runs) - 1; i >= 0; i-- {
		runs = append(runs, f.runs[i])
	}
	return runs, nil
}

func (f *fakeStorage) StartJobRun(_ context.Context, run store.JobRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.startErr != nil {
		return f.startErr
	}
	f.runs = append(f.runs, run)
	return nil
}

func (f *fakeStorage) EndJobRun(_ context.Context, run store.JobRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.runs {
		if f.runs[i].ID == run.ID {
			f.runs[i] = run
		}
	}
	return nil
}

func setupJob(name string, every time.Duration, run func(context.Context, *Run) error) Job {
	return Job{Name: name, Every: every, Run: run}
}

func setupDailyJob(name, daily string, days int, run func(context.Context, *Run) error) Job {
	return Job{Name: name, Daily: daily, Days: days, Run: run}
}

func setupScheduler(t *testing.T, storage Storage, list ...Job) *Scheduler {
	t.Helper()
	declared := map[string]Job{}
	for _, job := range list {
		declared[job.Name] = job
	}
	s, err := Open(t.Context(), storage, declared, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return s
}

func keptRuns(t *testing.T, storage Storage) []store.JobRecord {
	t.Helper()
	runs, err := storage.JobRuns(t.Context())
	require.NoError(t, err)
	return runs
}

func listed(t *testing.T, s *Scheduler) []State {
	t.Helper()
	states, err := s.List(t.Context())
	require.NoError(t, err)
	return states
}

func untilStopped(ctx context.Context, _ *Run) error {
	<-ctx.Done()
	return ctx.Err()
}

func Test_Scheduler_Schedule(t *testing.T) {
	t.Run("a missed time runs once at the start", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var runs atomic.Int32
			storage := &fakeStorage{runs: []store.JobRecord{{
				ID: "old", Job: "a", StartedAt: time.Now().Add(-5 * time.Hour), StartedBy: store.StartedBySchedule, State: store.JobDone,
			}}}
			s := setupScheduler(t, storage, setupJob("a", time.Hour, func(context.Context, *Run) error {
				runs.Add(1)
				return nil
			}))

			s.Schedule()
			time.Sleep(30 * time.Minute)
			assert.Equal(t, int32(1), runs.Load())

			time.Sleep(time.Hour)
			assert.Equal(t, int32(2), runs.Load())
			s.Stop(time.Minute)
		})
	})

	t.Run("a time reached while the job runs is skipped", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			var runs atomic.Int32
			s := setupScheduler(t, &fakeStorage{}, setupJob("a", time.Minute, func(context.Context, *Run) error {
				runs.Add(1)
				<-release
				return nil
			}))

			s.Schedule()
			time.Sleep(3*time.Minute + time.Second)
			assert.Equal(t, int32(1), runs.Load())

			close(release)
			time.Sleep(time.Minute)
			assert.Equal(t, int32(2), runs.Load())
			s.Stop(time.Minute)
		})
	})

	t.Run("a missed day runs at once on start and the next waits its days", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			setupNoon()
			var runs atomic.Int32
			storage := &fakeStorage{runs: []store.JobRecord{{
				ID: "old", Job: "a", StartedAt: dayAt(-8, 15), StartedBy: store.StartedBySchedule, State: store.JobDone,
			}}}
			s := setupScheduler(t, storage, setupDailyJob("a", "15:00", 7, func(context.Context, *Run) error {
				runs.Add(1)
				return nil
			}))

			s.Schedule()
			synctest.Wait()
			assert.Equal(t, int32(1), runs.Load())

			time.Sleep(3 * time.Hour)
			assert.Equal(t, int32(1), runs.Load())
			s.Stop(time.Minute)
		})
	})

	t.Run("two jobs run side by side", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			block := func(context.Context, *Run) error {
				<-release
				return nil
			}
			s := setupScheduler(t, &fakeStorage{}, setupJob("a", time.Hour, block), setupJob("b", time.Hour, block))

			s.Schedule()
			synctest.Wait()

			states := listed(t, s)
			require.Len(t, states, 2)
			assert.NotNil(t, states[0].Running)
			assert.NotNil(t, states[1].Running)
			close(release)
			s.Stop(time.Minute)
		})
	})
}

func Test_Scheduler_Open(t *testing.T) {
	t.Run("the due time comes from the last start kept", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			last := time.Now().Add(-20 * time.Minute)
			storage := &fakeStorage{runs: []store.JobRecord{{
				ID: "old", Job: "a", StartedAt: last, StartedBy: store.StartedBySchedule, State: store.JobDone,
			}}}
			s := setupScheduler(t, storage, setupJob("a", time.Hour, untilStopped))

			states := listed(t, s)
			require.Len(t, states, 1)
			assert.True(t, last.Add(time.Hour).Equal(states[0].Next))
			s.Stop(time.Minute)
		})
	})

	t.Run("an instance with no run is due at the first coming of the hour", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			setupNoon()
			s := setupScheduler(t, &fakeStorage{}, setupDailyJob("a", "15:00", 7, untilStopped))

			states := listed(t, s)
			require.Len(t, states, 1)
			assert.True(t, dayAt(0, 15).Equal(states[0].Next), "next %v, want %v", states[0].Next, dayAt(0, 15))
			s.Stop(time.Minute)
		})
	})
}

func Test_Scheduler_Days(t *testing.T) {
	cases := []struct {
		name      string
		days      int
		manual    bool
		err       error
		cancel    bool
		interrupt bool
		wantDay   int
	}{
		{name: "a success at the hour is due 7 days later", days: 7, wantDay: 7},
		{name: "a manual success at the hour is due 7 days later", days: 7, manual: true, wantDay: 7},
		{name: "a failed run is due the next day at the hour", days: 7, err: errOwn, wantDay: 1},
		{name: "a canceled run is due the next day at the hour", days: 7, cancel: true, wantDay: 1},
		{name: "a run interrupted by the stop is due the next day at the hour", days: 7, interrupt: true, wantDay: 1},
		{name: "an hour every day is due the next day after a success", days: 1, wantDay: 1},
		{name: "no days given is due the next day after a success", days: 0, wantDay: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				setupNoon()
				run := func(context.Context, *Run) error { return c.err }
				if c.cancel || c.interrupt {
					run = untilStopped
				}
				storage := &fakeStorage{}
				job := setupDailyJob("a", "15:00", c.days, run)
				s := setupScheduler(t, storage, job)
				if c.manual {
					time.Sleep(3 * time.Hour)
					require.NoError(t, s.Start("a", store.StartedByAdministrator))
				} else {
					s.Schedule()
					time.Sleep(3 * time.Hour)
				}
				synctest.Wait()
				if c.cancel {
					require.NoError(t, s.Cancel("a"))
					synctest.Wait()
				}
				assert.True(t, dayAt(c.wantDay, 15).Equal(listed(t, s)[0].Next), "next %v, want %v", listed(t, s)[0].Next, dayAt(c.wantDay, 15))
				s.Stop(time.Minute)

				reopened := setupScheduler(t, storage, job)
				assert.True(t, dayAt(c.wantDay, 15).Equal(listed(t, reopened)[0].Next), "next %v, want %v", listed(t, reopened)[0].Next, dayAt(c.wantDay, 15))
				reopened.Stop(time.Minute)
			})
		})
	}
}

func Test_Scheduler_Start_manual(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := setupScheduler(t, &fakeStorage{}, setupJob("a", time.Hour, untilStopped))
		time.Sleep(5 * time.Minute)

		require.NoError(t, s.Start("a", store.StartedByAdministrator))

		states := listed(t, s)
		require.Len(t, states, 1)
		assert.True(t, time.Now().Add(time.Hour).Equal(states[0].Next))
		s.Stop(time.Minute)
	})
}

func Test_Scheduler_List_progress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		s := setupScheduler(t, &fakeStorage{}, setupJob("a", 0, func(_ context.Context, run *Run) error {
			run.Tell("copying", 2, 5)
			run.Summarize("  Two records copied.  ")
			<-release
			return nil
		}))
		require.NoError(t, s.Start("a", store.StartedByAdministrator))
		synctest.Wait()

		running := listed(t, s)[0]
		require.NotNil(t, running.Running)
		assert.Equal(t, "copying", running.Running.Step)
		assert.Equal(t, "Two records copied.", running.Running.Summary)
		assert.Equal(t, int64(2), running.Running.Done)
		assert.Equal(t, int64(5), running.Running.Total)
		assert.Empty(t, running.Runs)

		close(release)
		synctest.Wait()

		ended := listed(t, s)[0]
		assert.Nil(t, ended.Running)
		require.Len(t, ended.Runs, 1)
		assert.Equal(t, store.JobDone, ended.Runs[0].State)
		assert.Equal(t, "copying", ended.Runs[0].Step)
		assert.Equal(t, int64(2), ended.Runs[0].Done)
		assert.Equal(t, int64(5), ended.Runs[0].Total)
		s.Stop(time.Minute)
	})
}

func Test_Scheduler_Stop(t *testing.T) {
	cases := []struct {
		name        string
		honours     bool
		timeout     time.Duration
		wantElapsed time.Duration
		wantState   store.JobState
	}{
		{name: "a job honouring its context is waited for", honours: true, timeout: time.Minute, wantState: store.JobInterrupted},
		{name: "a job ignoring its context is given up after the timeout", timeout: time.Second, wantElapsed: time.Second, wantState: store.JobRunning},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				release := make(chan struct{})
				run := func(context.Context, *Run) error {
					<-release
					return nil
				}
				if c.honours {
					run = untilStopped
				}
				storage := &fakeStorage{}
				s := setupScheduler(t, storage, setupJob("a", 0, run))
				require.NoError(t, s.Start("a", store.StartedByAdministrator))
				synctest.Wait()
				began := time.Now()

				s.Stop(c.timeout)

				assert.Equal(t, c.wantElapsed, time.Since(began))
				runs := keptRuns(t, storage)
				require.Len(t, runs, 1)
				assert.Equal(t, c.wantState, runs[0].State)
				close(release)
				synctest.Wait()
			})
		})
	}
}
