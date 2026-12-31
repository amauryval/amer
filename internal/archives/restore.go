package archives

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

const (
	stagingDir  = "restoring"
	replacedDir = "restored"

	stepCheck   = "check"
	stepReplace = "replace"
)

// Restoration is what an archive is restored with.
type Restoration struct {
	// Archive is a name of the disk or of the storage, or the path of a file, encrypted or not.
	Archive string
	// Open is what the instance opens its database with: series, hooks and administrator's role.
	Open store.Options
	// Run is the run of the job that restores, recorded in the database restored.
	Run store.JobRecord
	// InPlace is what is archived before it is replaced, nil when there is no database.
	InPlace *Source
	Tell    Tell
}

// Restore checks an archive aside, archives what is in place, then commits the replacement, which
// Apply carries out. Until the commit, a failure or ctx leaves everything as it was.
func (a *Archives) Restore(ctx context.Context, r Restoration) (err error) {
	release, err := a.take(ctx)
	if err != nil {
		return err
	}
	defer release()
	staging := filepath.Join(a.workDir, stagingDir)
	if err := errors.Join(a.removeTemporary(), os.RemoveAll(staging)); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			err = errors.Join(err, os.RemoveAll(staging))
		}
	}()
	if err := a.prepare(ctx, r, staging); err != nil {
		return err
	}
	if r.InPlace != nil {
		defer a.forget()
		if _, err := a.make(ctx, Restore, *r.InPlace, r.Tell); err != nil {
			return inPlaceFailure(err)
		}
	}
	r.tell(stepReplace)
	if err := ctx.Err(); err != nil {
		return err
	}
	if !jobs.Finish(ctx) {
		return context.Canceled
	}
	if err := os.Rename(staging, filepath.Join(a.workDir, replacedDir)); err != nil {
		return fmt.Errorf("commit the restore: %w", err)
	}
	committed = true
	// Committed: a failure from here would not undo it.
	if err := disk.SyncDirectory(a.workDir); err != nil {
		a.logger.Error("sync the committed restore", "error", err)
	}
	return nil
}

// inPlaceFailure says what failed, a full disk keeping disk_full at the head of its message.
func inPlaceFailure(err error) error {
	if errors.Is(err, disk.ErrFull) {
		return err
	}
	return fmt.Errorf("archive what is in place: %w", err)
}

func (r Restoration) tell(step string) {
	if r.Tell != nil {
		r.Tell(step, 0, 0)
	}
}

// prepare unpacks the archive into staging and makes it the database to put in place.
func (a *Archives) prepare(ctx context.Context, r Restoration, staging string) (err error) {
	archive, cleanup, err := a.bring(ctx, r.Archive, r.Tell)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, cleanup()) }()
	if err := a.stage(ctx, archive, staging, r.Open.Series, r.Tell); err != nil {
		return err
	}
	r.tell(stepCheck)
	options := r.Open
	options.Dir, options.Listener, options.BeforeFiles, options.Checking = staging, nil, nil, true
	if err := checkStaged(ctx, options, r.Run); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return stagedRefusal(err)
	}
	return removeBeside(staging)
}

// stagedRefusal tells what the migrations refuse apart from a damaged database.
func stagedRefusal(err error) error {
	var refused *store.MigrationError
	if errors.As(err, &refused) {
		return &Refusal{Reason: MigrationsRefused, cause: err}
	}
	return &Refusal{Reason: Damaged, cause: err}
}

// checkStaged opens the database as an instance would, verifies it, gives it a new epoch and records
// the run that brought it.
func checkStaged(ctx context.Context, options store.Options, run store.JobRecord) (err error) {
	staged, err := store.Open(ctx, options)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, staged.Close()) }()
	if err := staged.Verify(ctx); err != nil {
		return err
	}
	if err := staged.NewEpoch(ctx); err != nil {
		return err
	}
	if err := endArchiveRun(ctx, staged); err != nil {
		return err
	}
	if err := staged.StartJobRun(ctx, run); err != nil {
		return err
	}
	run.State, run.FinishedAt = store.JobDone, time.Now()
	return staged.EndJobRun(ctx, run)
}

// endArchiveRun says done the run that made the archive restored: its copy of the database, taken on
// the way, holds it under way.
func endArchiveRun(ctx context.Context, staged *store.Store) error {
	runs, err := staged.JobRuns(ctx)
	if err != nil {
		return err
	}
	for _, run := range runs {
		if run.Job == jobs.ArchiveJob && run.State == store.JobRunning {
			run.State, run.FinishedAt = store.JobDone, run.StartedAt
			if err := staged.EndJobRun(ctx, run); err != nil {
				return err
			}
		}
	}
	return nil
}

// removeBeside removes what the opening left beside the database, its log having to be empty.
func removeBeside(staging string) error {
	database := filepath.Join(staging, store.DatabaseFile)
	info, err := os.Stat(database + "-wal")
	if err == nil && info.Size() > 0 {
		return errors.New("the log of the database restored was not written back")
	}
	for _, path := range []string{database + "-wal", database + "-shm", filepath.Join(staging, store.LockName)} {
		if err := removeIfThere(path); err != nil {
			return err
		}
	}
	return disk.SyncDirectory(staging)
}
