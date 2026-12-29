package amer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
	"uuid"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/store"
)

// Restore replaces the data of the work directory by those of an archive, the instance being
// stopped, ErrLocked otherwise. archive is a name of the disk or of the storage, or the path of a
// file, encrypted or not. It closes the registrations, as Run does.
func (a *App) Restore(ctx context.Context, archive string) (err error) {
	if err := errors.Join(a.start(), a.options.Archives.check()); err != nil {
		return err
	}
	release, err := store.LockDir(ctx, a.options.WorkDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()
	if err := archives.Apply(a.options.WorkDir); err != nil {
		return err
	}
	contents, err := files.Open(a.options.WorkDir)
	if err != nil {
		return fmt.Errorf("open the files: %w", err)
	}
	defer func() { err = errors.Join(err, contents.Close()) }()
	keeper, err := a.newArchives()
	if err != nil {
		return err
	}
	inPlace, err := a.stoppedSource(contents)
	if err != nil {
		return err
	}
	err = keeper.Restore(ctx, archives.Restoration{
		Archive: archive, Open: a.storeOptions(a.options.WorkDir), InPlace: inPlace,
		Run: store.JobRecord{ID: uuid.NewV7().String(), Job: jobs.RestoreJob, StartedAt: time.Now(),
			StartedBy: store.StartedByAdministrator, State: store.JobRunning},
	})
	if err != nil {
		return err
	}
	return archives.Apply(a.options.WorkDir)
}

// stoppedSource is what a stopped instance archives, nil without a database.
func (a *App) stoppedSource(contents archives.Contents) (*archives.Source, error) {
	_, err := os.Stat(filepath.Join(a.options.WorkDir, store.DatabaseFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find the database: %w", err)
	}
	return &archives.Source{Contents: contents, Snapshot: func(ctx context.Context, path string) error {
		if err := store.SnapshotDatabase(ctx, a.options.WorkDir, path); err != nil {
			return fmt.Errorf("%w; if %s is broken, move it out of the work directory to restore without it",
				err, store.DatabaseFile)
		}
		return nil
	}}, nil
}
