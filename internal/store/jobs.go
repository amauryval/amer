package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

const (
	keptJobRuns = 20
	maxJobText  = 2000 // in characters
)

// SetJobHistory supplies the retention limit before the job scheduler starts.
func (s *Store) SetJobHistory(limit func() int) {
	s.jobHistory = limit
}

func (s *Store) jobHistoryLimit() int {
	if s.jobHistory == nil {
		return keptJobRuns
	}
	return s.jobHistory()
}

// JobState is how a run of a job stands.
type JobState string

// The states of a run.
const (
	JobRunning     JobState = "running"
	JobDone        JobState = "done"
	JobFailed      JobState = "failed"
	JobCanceled    JobState = "canceled"
	JobInterrupted JobState = "interrupted"
)

// JobStarter is who started a run.
type JobStarter string

// Who starts a run.
const (
	StartedBySchedule      JobStarter = "schedule"
	StartedByAdministrator JobStarter = "administrator"
	StartedByProject       JobStarter = "project"
)

// JobRecord is one run of a job.
type JobRecord struct {
	ID        string
	Job       string
	StartedAt time.Time
	// FinishedAt is zero while the run is under way, and for one cut by a crash.
	FinishedAt  time.Time
	StartedBy   JobStarter
	State       JobState
	Step        string
	Done, Total int64
	Error       string
	Summary     string
}

// StartJobRun records a run under way.
func (s *Store) StartJobRun(ctx context.Context, run JobRecord) error {
	return s.Write(ctx, func(tx *Tx) error {
		_, err := tx.exec("INSERT INTO _jobs (id, job, started_at, started_by, state) VALUES (?, ?, ?, ?, ?)",
			run.ID, run.Job, formatInstant(run.StartedAt), string(run.StartedBy), string(run.State))
		return err
	})
}

// EndJobRun records how a run ended, and keeps the last ones of its job.
func (s *Store) EndJobRun(ctx context.Context, run JobRecord) error {
	return s.Write(ctx, func(tx *Tx) error {
		_, err := tx.exec(`UPDATE _jobs SET finished_at = ?, state = ?, step = ?, done = ?, total = ?, error = ?, summary = ?
			WHERE id = ?`, formatInstant(run.FinishedAt), string(run.State), run.Step, run.Done, run.Total,
			cutRunes(run.Error, maxJobText), cutRunes(run.Summary, maxJobText), run.ID)
		if err != nil {
			return err
		}
		_, err = tx.exec(`DELETE FROM _jobs WHERE job = ? AND _rowid NOT IN
			(SELECT _rowid FROM _jobs WHERE job = ? ORDER BY _rowid DESC LIMIT ?)`, run.Job, run.Job, s.jobHistoryLimit())
		return err
	})
}

// InterruptJobRuns says interrupted the runs a former instance left under way.
func (s *Store) InterruptJobRuns(ctx context.Context) error {
	return s.Write(ctx, func(tx *Tx) error {
		_, err := tx.exec(`DELETE FROM _jobs WHERE _rowid IN (
			SELECT row_id FROM (
				SELECT _rowid AS row_id, row_number() OVER (PARTITION BY job ORDER BY _rowid DESC) AS position
				FROM _jobs WHERE job IN (SELECT job FROM _jobs WHERE state = ?)
			) WHERE position > ?
		)`, string(JobRunning), s.jobHistoryLimit())
		if err != nil {
			return err
		}
		_, err = tx.exec("UPDATE _jobs SET state = ? WHERE state = ?", string(JobInterrupted), string(JobRunning))
		return err
	})
}

// JobRuns lists the runs kept of every job, latest first.
func (s *Store) JobRuns(ctx context.Context) ([]JobRecord, error) {
	var runs []JobRecord
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, _ *catalog) error {
		rows, err := tx.QueryContext(ctx, `SELECT id, job, started_at, finished_at, started_by, state, step,
			done, total, error, summary FROM _jobs ORDER BY _rowid DESC`)
		if err != nil {
			return fmt.Errorf("read the runs of the jobs: %w", err)
		}
		defer func() { _ = rows.Close() }()
		runs = nil
		for rows.Next() {
			run, err := scanJobRun(rows)
			if err != nil {
				return fmt.Errorf("read a run of a job: %w", err)
			}
			runs = append(runs, run)
		}
		return rows.Err()
	})
	return runs, err
}

func scanJobRun(rows *sql.Rows) (JobRecord, error) {
	var run JobRecord
	var started string
	var finished sql.NullString
	err := rows.Scan(&run.ID, &run.Job, &started, &finished, &run.StartedBy, &run.State, &run.Step,
		&run.Done, &run.Total, &run.Error, &run.Summary)
	if err != nil {
		return JobRecord{}, err
	}
	if run.StartedAt, err = time.Parse(InstantLayout, started); err != nil {
		return JobRecord{}, err
	}
	if finished.Valid {
		run.FinishedAt, err = time.Parse(InstantLayout, finished.String)
	}
	return run, err
}

func cutRunes(text string, limit int) string {
	count := 0
	for i := range text {
		if count == limit {
			return text[:i]
		}
		count++
	}
	return text
}
