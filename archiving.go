package amer

import (
	"context"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/settings"
	"github.com/amauryval/amer/internal/store"
)

// archiving is the archives of one instance under way, restart ending it to start another.
type archiving struct {
	*archives.Archives

	app       *App
	storage   *store.Store
	contents  archives.Contents
	scheduler *jobs.Scheduler
	restart   context.CancelFunc
	retention func() archives.Retention
}

// beforeFiles archives the database before the files of the components are applied to it.
func beforeFiles(keeper *archives.Archives, contents archives.Contents) func(context.Context,
	func(context.Context, string) error,
) (func() error, error) {
	return func(ctx context.Context, snapshot func(context.Context, string) error) (func() error, error) {
		name, err := keeper.Make(ctx, archives.Change, archives.Source{Snapshot: snapshot, Contents: contents}, nil)
		if err != nil {
			return nil, err
		}
		return func() error { return keeper.Discard(name) }, nil
	}
}

func (a *archiving) source() archives.Source {
	return archives.Source{Snapshot: a.storage.Snapshot, Contents: a.contents}
}

// jobs are those of Amer, the archive being due every so many days at the hour given.
func (a *archiving) jobs(days int, at string) map[string]jobs.Job {
	return map[string]jobs.Job{
		jobs.ArchiveJob: {Name: jobs.ArchiveJob, Daily: at, Days: days, Run: a.archive},
		// Started by AskRestore alone, which gives it what to restore.
		jobs.RestoreJob: {Name: jobs.RestoreJob},
	}
}

func (a *archiving) archive(ctx context.Context, run *jobs.Run) error {
	reason := archives.Asked
	if jobs.RecordOf(ctx).StartedBy == store.StartedBySchedule {
		reason = archives.Night
	}
	return a.Rotate(ctx, reason, a.source(), run.Tell, a.retention())
}

func retentionOf(values settings.Values) archives.Retention {
	return archives.Retention{Days: values.ArchiveKeepDays, Weeks: values.ArchiveKeepWeeks, Others: values.ArchiveKeepOthers}
}

// AskRestore starts the restore of an archive, the instance starting again once it is committed.
func (a *archiving) AskRestore(name string) error {
	return a.scheduler.StartWith(jobs.RestoreJob, store.StartedByAdministrator,
		func(ctx context.Context, run *jobs.Run) error {
			source := a.source()
			err := a.Restore(ctx, archives.Restoration{
				Archive: name, Open: a.app.storeOptions(a.app.options.WorkDir), InPlace: &source,
				Run: jobs.RecordOf(ctx), Tell: run.Tell,
			})
			if err == nil {
				a.restart()
			}
			return err
		})
}
