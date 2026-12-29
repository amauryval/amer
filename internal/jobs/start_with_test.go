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

var errOwn = errors.New("the job's own run")

func ownRun(context.Context, *Run) error { return errOwn }

func succeeds(context.Context, *Run) error { return nil }

func Test_Scheduler_StartWith(t *testing.T) {
	cases := []struct {
		name      string
		job       string
		running   bool
		run       func(context.Context, *Run) error
		wantErr   error
		wantState store.JobState
		wantError string
	}{
		{name: "a job not declared", job: "missing", run: succeeds, wantErr: store.ErrNotFound},
		{name: "a run under way", job: "a", running: true, run: succeeds, wantErr: ErrRunning},
		{name: "a given run in place of the job's", job: "a", run: succeeds, wantState: store.JobDone},
		{name: "no run keeps the job's", job: "a", wantState: store.JobFailed, wantError: errOwn.Error()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				storage := &fakeStorage{}
				s := setupScheduler(t, storage, setupJob("a", 0, ownRun))
				if c.running {
					require.NoError(t, s.StartWith("a", store.StartedByAdministrator, untilStopped))
					synctest.Wait()
				}

				assertErr(t, c.wantErr, s.StartWith(c.job, store.StartedByAdministrator, c.run))
				if c.wantState != "" {
					synctest.Wait()
					runs := keptRuns(t, storage)
					require.Len(t, runs, 1)
					assert.Equal(t, c.wantState, runs[0].State)
					assert.Equal(t, c.wantError, runs[0].Error)
				}
				s.Stop(time.Minute)
			})
		})
	}
}

func Test_RecordOf(t *testing.T) {
	t.Run("a context of no run", func(t *testing.T) {
		assert.Equal(t, store.JobRecord{}, RecordOf(t.Context()))
	})
	t.Run("the run a job is called for", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			seen := make(chan store.JobRecord, 1)
			storage := &fakeStorage{}
			s := setupScheduler(t, storage, setupJob("a", 0, func(ctx context.Context, _ *Run) error {
				seen <- RecordOf(ctx)
				return nil
			}))
			require.NoError(t, s.Start("a", store.StartedByProject))

			record := <-seen
			synctest.Wait()
			runs := keptRuns(t, storage)
			require.Len(t, runs, 1)
			assert.NotEmpty(t, record.ID)
			assert.Equal(t, runs[0].ID, record.ID)
			assert.Equal(t, "a", record.Job)
			assert.Equal(t, store.StartedByProject, record.StartedBy)
			assert.Equal(t, store.JobRunning, record.State)
			s.Stop(time.Minute)
		})
	})
}
