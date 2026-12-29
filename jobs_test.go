package amer_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/store"
)

func jobRuns(ctx context.Context, app *amer.App) ([]string, error) {
	rows, err := app.Query(ctx, "SELECT state || ' by ' || started_by FROM _jobs ORDER BY _rowid")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var runs []string
	for rows.Next() {
		var run string
		if err := rows.Scan(&run); err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func Test_App_Job(t *testing.T) {
	valid := amer.Job{Name: "a", Run: func(context.Context, *amer.JobRun) error { return nil }}
	cases := []struct {
		name string
		jobs []amer.Job
	}{
		{name: "an invalid name", jobs: []amer.Job{{Name: "Bad Name", Run: valid.Run}}},
		{name: "no Run", jobs: []amer.Job{{Name: "a"}}},
		{name: "added twice", jobs: []amer.Job{valid, valid}},
		{name: "both Every and Daily", jobs: []amer.Job{{Name: "a", Every: time.Hour, Daily: "03:00", Run: valid.Run}}},
		{name: "a period under a minute", jobs: []amer.Job{{Name: "a", Every: 30 * time.Second, Run: valid.Run}}},
		{name: "a daily hour of 24:00", jobs: []amer.Job{{Name: "a", Daily: "24:00", Run: valid.Run}}},
		{name: "a reserved name", jobs: []amer.Job{{Name: "_x", Run: valid.Run}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, _ := setupApp(t, setupOptions(t))
			for _, job := range c.jobs {
				app.Job(job)
			}

			assert.Error(t, app.Run(t.Context()))
		})
	}
}

func Test_App_StartJob(t *testing.T) {
	cases := []struct {
		name    string
		started bool
		stopped bool
		job     string
		twice   bool
		wantErr error
	}{
		{name: "before Run", job: "a", wantErr: amer.ErrClosed},
		{name: "a declared job", started: true, job: "a"},
		{name: "an unknown name", started: true, job: "missing", wantErr: amer.ErrNotFound},
		{name: "an archive of Amer", started: true, job: "_archive", wantErr: amer.ErrNotFound},
		{name: "a restore of Amer", started: true, job: "_restore", wantErr: amer.ErrNotFound},
		{name: "a run under way", started: true, job: "a", twice: true, wantErr: amer.ErrJobRunning},
		{name: "after Run", started: true, stopped: true, job: "a", wantErr: amer.ErrClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, logs := setupApp(t, setupOptions(t))
			app.Job(amer.Job{Name: "a", Run: func(ctx context.Context, _ *amer.JobRun) error {
				<-ctx.Done()
				return nil
			}})
			if c.started {
				_, stop := startApp(t, app, logs)
				if c.stopped {
					require.NoError(t, stop())
				}
			}

			err := app.StartJob(c.job)
			if c.twice {
				require.NoError(t, err)
				err = app.StartJob(c.job)
			}

			if c.wantErr == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, c.wantErr)
			}
		})
	}
}

func Test_App_StartJob_inside(t *testing.T) {
	cases := []struct {
		name   string
		inHook bool
	}{
		{name: "inside a write"},
		{name: "inside a hook", inHook: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupOptions(t)
			app, logs := setupApp(t, options)
			app.Job(amer.Job{Name: "a", Run: func(context.Context, *amer.JobRun) error { return nil }})
			if c.inHook {
				app.Hook(amer.Hook{Table: "items", After: func(context.Context, amer.Change) error {
					return app.StartJob("a")
				}})
			}
			_, _ = startApp(t, app, logs)

			require.NoError(t, app.Write(t.Context(), func(tx *amer.Tx) error {
				if _, err := tx.Create("items", amer.Record{"title": "kept"}); err != nil {
					return err
				}
				if c.inHook {
					return nil
				}
				return app.StartJob("a")
			}))

			require.Eventually(t, func() bool {
				runs, err := jobRuns(t.Context(), app)
				return err == nil && slices.Equal(runs, []string{"done by project"})
			}, 5*time.Second, 5*time.Millisecond)
		})
	}
}

func Test_App_Job_interrupted(t *testing.T) {
	options := setupOptions(t)
	storage, err := store.Open(t.Context(), store.Options{Dir: options.WorkDir, Logger: slog.New(slog.DiscardHandler)})
	require.NoError(t, err)
	require.NoError(t, storage.StartJobRun(t.Context(), store.JobRecord{ID: "r1", Job: "a", StartedAt: time.Now(),
		StartedBy: store.StartedBySchedule, State: store.JobRunning}))
	require.NoError(t, storage.Close())
	app, logs := setupApp(t, options)
	app.Job(amer.Job{Name: "a", Run: func(context.Context, *amer.JobRun) error { return nil }})

	_, _ = startApp(t, app, logs)

	runs, err := jobRuns(t.Context(), app)
	require.NoError(t, err)
	assert.Equal(t, []string{"interrupted by schedule"}, runs)
}
