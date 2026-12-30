package tablecopy

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type progress struct {
	step        string
	done, total int64
}

func titleOf(i int) string {
	return fmt.Sprintf("r%04d", i)
}

func rowsOf(n int) []map[string]any {
	rows := make([]map[string]any, n)
	for i := range rows {
		rows[i] = map[string]any{"title": titleOf(i), "count": i + 1}
	}
	return rows
}

func titlesOf(n int) []any {
	titles := make([]any, n)
	for i := range titles {
		titles[i] = titleOf(i)
	}
	return titles
}

func setupLeaveOut(st *flakyStore, name string, fields ...Field) Request {
	req := setupRequest(st, name, fields...)
	req.LeaveOut = true
	return req
}

func Test_Copier_Copy(t *testing.T) {
	titleRequired := Field{Column: "title", Name: "title", Type: schema.Text, Required: true}
	refusing := []map[string]any{{"title": "a", "count": 1}, {"count": 2}}
	cases := []struct {
		name        string
		rows        []map[string]any
		fields      []Field
		leaveOut    bool
		wantRefused int64
		wantTitles  []any
	}{
		{
			name:        "refused rows fail the copy when not left out",
			rows:        refusing,
			fields:      []Field{titleRequired, fieldCount},
			wantRefused: 1,
		},
		{
			name:       "refused rows left out, the others copied",
			rows:       refusing,
			fields:     []Field{titleRequired, fieldCount},
			leaveOut:   true,
			wantTitles: []any{"a"},
		},
		{
			name:       "rows copied in the order of the file over several batches",
			rows:       rowsOf(2500),
			fields:     []Field{fieldTitle, fieldCount},
			wantTitles: titlesOf(2500),
		},
		{
			name:   "a file of no row copies an empty table",
			fields: []Field{fieldTitle, fieldCount},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := setupStore(t)
			copier, _ := setupCopier(t, st, setupFiles(c.rows...), 0)
			req := setupRequest(st, "items", c.fields...)
			req.LeaveOut = c.leaveOut
			started, err := copier.Copy(t.Context(), fileSource, req)
			if c.wantRefused > 0 {
				var refused *RefusedError
				require.ErrorAs(t, err, &refused)
				assert.Equal(t, c.wantRefused, refused.Rows)
				assert.Zero(t, st.changes)
				assert.Nil(t, tableOf(st, "items"))
				runs, err := st.JobRuns(t.Context())
				require.NoError(t, err)
				assert.Empty(t, runs)
				return
			}
			require.NoError(t, err)
			run := waitRun(t, st)
			assert.Equal(t, store.JobDone, run.State)
			assert.Equal(t, "copied", run.Step)
			assert.Equal(t, int64(len(c.wantTitles)), run.Done)
			assert.Equal(t, int64(len(c.rows)), run.Total)
			assert.Equal(t, "items", started.Table)
			assert.Equal(t, c.wantTitles, valuesOf(t, st, "items", "title"))
			table := tableOf(st, "items")
			require.NotNil(t, table)
			assert.False(t, table.API)
			_, err = st.Change(t.Context(), store.SchemaChange{Version: started.Version,
				Change: schema.Change{Table: "items", Put: openDefinition()}})
			require.NoError(t, err)
		})
	}
}

func Test_Copier_Copy_leftover(t *testing.T) {
	st := setupStore(t)
	setupTable(t, st, "leftover", true)
	copier, sched := setupCopier(t, st, setupFiles(rowsOf(1)...), 0)
	_, err := copier.Copy(t.Context(), fileSource, setupRequest(st, "items", fieldTitle, fieldCount))
	var conflict *store.SchemaConflictError
	require.ErrorAs(t, err, &conflict)
	assert.Nil(t, tableOf(st, "items"))
	assert.Nil(t, tableOf(st, "leftover"))
	waitRun(t, st)
	require.Eventually(t, func() bool { return !sched.Running(jobs.TableJob) }, 10*time.Second, time.Millisecond)
	started, err := copier.Copy(t.Context(), fileSource, setupRequest(st, "items", fieldTitle, fieldCount))
	require.NoError(t, err)
	assert.Equal(t, "items", started.Table)
	waitRun(t, st)
	assert.Equal(t, []any{titleOf(0)}, valuesOf(t, st, "items", "title"))
}

func Test_Copier_Copy_fails(t *testing.T) {
	cases := []struct {
		name         string
		streamErr    error
		leaveOut     bool
		roomFailAt   int
		changeErr    error
		startErr     error
		removeErr    error
		wantCopyErr  error
		wantRunError string
		wantChanges  int
	}{
		{
			name:         "a file that cannot be read removes the table",
			streamErr:    errStream,
			leaveOut:     true,
			wantRunError: errStream.Error(),
			wantChanges:  1,
		},
		{
			name:        "a file that cannot be read is the error of the copy when it is checked",
			streamErr:   errStream,
			wantCopyErr: errStream,
		},
		{
			name:         "no room on the disk for a batch removes the table",
			roomFailAt:   2,
			wantRunError: errNoRoom.Error(),
			wantChanges:  1,
		},
		{
			name:        "no room on the disk at the start makes no table",
			roomFailAt:  1,
			wantCopyErr: errNoRoom,
		},
		{
			name:         "a table the schema refuses removes nothing and fails the run",
			changeErr:    errChange,
			wantCopyErr:  errChange,
			wantRunError: errNotCreated.Error(),
			wantChanges:  1,
		},
		{
			name:        "a run that cannot be recorded makes no table",
			startErr:    errStart,
			wantCopyErr: errStart,
		},
		{
			name:         "a leftover copy that cannot be removed makes no table",
			removeErr:    errRemove,
			wantCopyErr:  errRemove,
			wantRunError: errNotCreated.Error(),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := setupStore(t)
			st.changeErr, st.removeErr, st.startErr = c.changeErr, c.removeErr, c.startErr
			files := setupFiles(rowsOf(3)...)
			files.streamErr = c.streamErr
			copier, _ := setupCopier(t, st, files, c.roomFailAt)
			req := setupRequest(st, "items", fieldTitle, fieldCount)
			req.LeaveOut = c.leaveOut
			_, err := copier.Copy(t.Context(), fileSource, req)
			if c.wantCopyErr != nil {
				require.ErrorIs(t, err, c.wantCopyErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, c.wantChanges, st.changes)
			if c.wantRunError == "" {
				runs, err := st.JobRuns(t.Context())
				require.NoError(t, err)
				assert.Empty(t, runs)
			} else {
				run := waitRun(t, st)
				assert.Equal(t, store.JobFailed, run.State)
				assert.Contains(t, run.Error, c.wantRunError)
			}
			assert.Nil(t, tableOf(st, "items"))
		})
	}
}

func Test_Copier_Copy_canceled(t *testing.T) {
	st := setupStore(t)
	started, release := make(chan struct{}), make(chan struct{})
	files := setupFiles(rowsOf(2)...)
	copier, sched := setupCopier(t, st, files, 0)
	files.before = func(rank int64) {
		if rank == 1 {
			close(started)
			select {
			case <-release:
			case <-t.Context().Done():
			}
		}
	}
	_, err := copier.Copy(t.Context(), fileSource, setupLeaveOut(st, "items", fieldTitle, fieldCount))
	require.NoError(t, err)
	<-started
	require.NoError(t, sched.Cancel(jobs.TableJob))
	close(release)
	run := waitRun(t, st)
	assert.Equal(t, store.JobCanceled, run.State)
	assert.Nil(t, tableOf(st, "items"))
}

func Test_Copier_Copy_busy(t *testing.T) {
	st := setupStore(t)
	started, release := make(chan struct{}), make(chan struct{})
	files := setupFiles(rowsOf(2)...)
	files.before = func(rank int64) {
		if rank == 1 {
			close(started)
			select {
			case <-release:
			case <-t.Context().Done():
			}
		}
	}
	copier, _ := setupCopier(t, st, files, 0)
	_, err := copier.Copy(t.Context(), fileSource, setupLeaveOut(st, "items", fieldTitle, fieldCount))
	require.NoError(t, err)
	<-started
	_, err = copier.Copy(t.Context(), fileSource, setupRequest(st, "other", fieldTitle))
	require.ErrorIs(t, err, jobs.ErrRunning)
	assert.Nil(t, tableOf(st, "other"))
	close(release)
	waitRun(t, st)
	assert.Equal(t, []any{titleOf(0), titleOf(1)}, valuesOf(t, st, "items", "title"))
}

func Test_Copier_Copy_progress(t *testing.T) {
	st := setupStore(t)
	seen := make(chan progress, 2)
	files := setupFiles(rowsOf(1500)...)
	copier, sched := setupCopier(t, st, files, 0)
	files.before = func(rank int64) {
		if rank != 1 && rank != 1001 {
			return
		}
		states, err := sched.List(context.Background())
		if err != nil || len(states) == 0 || states[0].Running == nil {
			seen <- progress{}
			return
		}
		seen <- progress{states[0].Running.Step, states[0].Running.Done, states[0].Running.Total}
	}
	_, err := copier.Copy(t.Context(), fileSource, setupLeaveOut(st, "items", fieldTitle, fieldCount))
	require.NoError(t, err)
	waitRun(t, st)
	close(seen)
	var steps []progress
	for p := range seen {
		steps = append(steps, p)
	}
	assert.Equal(t, []progress{{"reading", 0, 1500}, {"copying", 1000, 1500}}, steps)
}
