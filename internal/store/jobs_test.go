package store

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var jobsEpoch = time.Date(2026, time.January, 10, 8, 0, 0, 0, time.UTC)

func setupJobRun(tb testing.TB, s *Store, id, job string, started time.Time) JobRecord {
	tb.Helper()
	run := JobRecord{ID: id, Job: job, StartedAt: started, StartedBy: StartedBySchedule, State: JobRunning}
	require.NoError(tb, s.StartJobRun(tb.Context(), run))
	return run
}

func finishJobRun(tb testing.TB, s *Store, run JobRecord, state JobState) {
	tb.Helper()
	run.State = state
	run.FinishedAt = run.StartedAt.Add(time.Second)
	require.NoError(tb, s.EndJobRun(tb.Context(), run))
}

func jobRunsOf(tb testing.TB, s *Store, job string) []JobRecord {
	tb.Helper()
	runs, err := s.JobRuns(tb.Context())
	require.NoError(tb, err)
	var kept []JobRecord
	for _, run := range runs {
		if run.Job == job {
			kept = append(kept, run)
		}
	}
	return kept
}

func Test_Store_EndJobRun_keepsLast(t *testing.T) {
	cases := []struct {
		name     string
		runs     int
		wantKept int
	}{
		{name: "fewer runs than the limit: all kept", runs: 3, wantKept: 3},
		{name: "more runs than the limit: the last 20 kept", runs: 22, wantKept: 20},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir()))
			other := setupJobRun(t, s, "b00", "b", jobsEpoch)
			finishJobRun(t, s, other, JobDone)

			for i := range c.runs {
				run := setupJobRun(t, s, fmt.Sprintf("a%02d", i), "a", jobsEpoch.Add(time.Duration(i)*time.Minute))
				finishJobRun(t, s, run, JobDone)
			}

			kept := jobRunsOf(t, s, "a")
			require.Len(t, kept, c.wantKept)
			assert.Equal(t, fmt.Sprintf("a%02d", c.runs-1), kept[0].ID)
			assert.Len(t, jobRunsOf(t, s, "b"), 1)
		})
	}
}

func Test_Store_EndJobRun_errorCut(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{name: "a short error is kept", text: "boom", want: "boom"},
		{name: "an error of 2000 characters is kept whole", text: strings.Repeat("a", 2000), want: strings.Repeat("a", 2000)},
		{name: "an error of 2001 characters is cut to 2000", text: strings.Repeat("a", 2001), want: strings.Repeat("a", 2000)},
		{name: "multi-byte characters are cut on a rune boundary", text: strings.Repeat("é", 2001), want: strings.Repeat("é", 2000)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir()))
			run := setupJobRun(t, s, "a1", "a", jobsEpoch)
			run.Error = c.text
			finishJobRun(t, s, run, JobFailed)

			kept := jobRunsOf(t, s, "a")
			require.Len(t, kept, 1)
			assert.Equal(t, c.want, kept[0].Error)
		})
	}
}

func Test_Store_InterruptJobRuns(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir()))
	setupJobRun(t, s, "a1", "a", jobsEpoch)
	setupJobRun(t, s, "b1", "b", jobsEpoch.Add(time.Second))
	finished := setupJobRun(t, s, "c1", "c", jobsEpoch.Add(2*time.Second))
	finishJobRun(t, s, finished, JobFailed)

	require.NoError(t, s.InterruptJobRuns(t.Context()))

	runs, err := s.JobRuns(t.Context())
	require.NoError(t, err)
	var states []JobState
	for _, run := range runs {
		states = append(states, run.State)
	}
	assert.Equal(t, []JobState{JobFailed, JobInterrupted, JobInterrupted}, states)
}

func Test_Store_JobRuns(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir()))
	first := JobRecord{ID: "a1", Job: "a", StartedAt: jobsEpoch.Add(123 * time.Millisecond),
		StartedBy: StartedByAdministrator, State: JobRunning}
	require.NoError(t, s.StartJobRun(t.Context(), first))
	first.State = JobDone
	first.FinishedAt = jobsEpoch.Add(time.Second + 456*time.Millisecond)
	first.Step, first.Done, first.Total = "copying", 2, 5
	require.NoError(t, s.EndJobRun(t.Context(), first))
	setupJobRun(t, s, "b1", "b", jobsEpoch.Add(2*time.Second))

	runs, err := s.JobRuns(t.Context())

	require.NoError(t, err)
	require.Len(t, runs, 2)
	assert.Equal(t, []string{"b1", "a1"}, []string{runs[0].ID, runs[1].ID})
	assert.True(t, runs[0].FinishedAt.IsZero())
	assert.True(t, first.StartedAt.Equal(runs[1].StartedAt))
	assert.True(t, first.FinishedAt.Equal(runs[1].FinishedAt))
	assert.Equal(t, first.StartedBy, runs[1].StartedBy)
	assert.Equal(t, JobDone, runs[1].State)
	assert.Equal(t, "copying", runs[1].Step)
	assert.Equal(t, int64(2), runs[1].Done)
	assert.Equal(t, int64(5), runs[1].Total)
}

func Test_Listener_JobRuns(t *testing.T) {
	spy := &listenerSpy{}
	opts := setupOptions(t.TempDir())
	opts.Listener = spy
	s := setupStore(t, opts)
	before := len(spy.written)

	run := setupJobRun(t, s, "a1", "a", jobsEpoch)
	finishJobRun(t, s, run, JobDone)

	assert.Empty(t, spy.written[before:])
}

func Test_Store_InterruptJobRuns_keepsLast(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir()))
	other := setupJobRun(t, s, "other", "other", jobsEpoch)
	finishJobRun(t, s, other, JobDone)
	for i := range keptJobRuns {
		run := setupJobRun(t, s, fmt.Sprint(i), "a", jobsEpoch.Add(time.Duration(i)*time.Minute))
		finishJobRun(t, s, run, JobDone)
	}
	setupJobRun(t, s, "last", "a", jobsEpoch.Add(time.Hour))

	require.NoError(t, s.InterruptJobRuns(t.Context()))

	kept := jobRunsOf(t, s, "a")
	require.Len(t, kept, keptJobRuns)
	assert.Equal(t, "last", kept[0].ID)
	assert.Equal(t, JobInterrupted, kept[0].State)
	assert.Equal(t, "1", kept[len(kept)-1].ID)
	require.Len(t, jobRunsOf(t, s, "other"), 1)
	assert.Equal(t, JobDone, jobRunsOf(t, s, "other")[0].State)
}

func Test_Store_JobSummary_upgrade(t *testing.T) {
	opts := setupOptions(t.TempDir())
	s := setupStore(t, opts)
	run := setupJobRun(t, s, "old", "a", jobsEpoch)
	finishJobRun(t, s, run, JobDone)
	require.NoError(t, s.Close())

	db, err := sql.Open("sqlite", filepath.Join(opts.Dir, DatabaseFile))
	require.NoError(t, err)
	_, err = db.Exec("ALTER TABLE _jobs DROP COLUMN summary")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	reopened := setupStore(t, opts)
	run = setupJobRun(t, reopened, "new", "a", jobsEpoch.Add(time.Minute))
	run.Summary = strings.Repeat("é", 2001)
	finishJobRun(t, reopened, run, JobDone)

	kept := jobRunsOf(t, reopened, "a")
	require.Len(t, kept, 2)
	assert.Equal(t, strings.Repeat("é", 2000), kept[0].Summary)
	assert.Equal(t, "old", kept[1].ID)
	assert.Empty(t, kept[1].Summary)
}

func Test_Store_JobHistoryUsesCurrentLimit(t *testing.T) {
	cases := []struct {
		name   string
		finish func(*testing.T, *Store, JobRecord)
		state  JobState
	}{
		{name: "end of a job", finish: func(t *testing.T, s *Store, run JobRecord) {
			finishJobRun(t, s, run, JobDone)
		}, state: JobDone},
		{name: "interrupted at restart", finish: func(t *testing.T, s *Store, _ JobRecord) {
			require.NoError(t, s.InterruptJobRuns(t.Context()))
		}, state: JobInterrupted},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir()))
			limit := 25
			s.SetJobHistory(func() int { return limit })
			for i := range 26 {
				run := setupJobRun(t, s, fmt.Sprint(i), "a", jobsEpoch.Add(time.Duration(i)*time.Minute))
				finishJobRun(t, s, run, JobDone)
			}
			require.Len(t, jobRunsOf(t, s, "a"), 25)

			last := setupJobRun(t, s, "last", "a", jobsEpoch.Add(time.Hour))
			limit = 20
			c.finish(t, s, last)

			kept := jobRunsOf(t, s, "a")
			require.Len(t, kept, 20)
			assert.Equal(t, last.ID, kept[0].ID)
			assert.Equal(t, c.state, kept[0].State)
			assert.Equal(t, "7", kept[len(kept)-1].ID)
		})
	}
}
