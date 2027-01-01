package amer

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/store"
)

const (
	sweepEvery  = time.Hour
	unheldDelay = 24 * time.Hour
)

// keepFiles cleans the directory of the contents now, then every hour. stop ends the cleaning and
// waits for it.
func keepFiles(ctx context.Context, storage *store.Store, contents *files.Dir, logger *slog.Logger, days func() int) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	var sweeping sync.WaitGroup
	sweeping.Go(func() { sweepUntilDone(ctx, storage, contents, logger, days) })
	return func() {
		cancel()
		sweeping.Wait()
	}
}

func sweepUntilDone(ctx context.Context, storage *store.Store, contents *files.Dir, logger *slog.Logger, days func() int) {
	ticker := time.NewTicker(sweepEvery)
	defer ticker.Stop()
	for {
		if err := sweepFilesAfter(ctx, storage, contents, time.Now(), time.Duration(days())*unheldDelay); err != nil && ctx.Err() == nil {
			logger.Error("remove the files nothing holds", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// sweepFiles removes what nothing has held for a day: the files no record holds, then the contents
// no file names.
func sweepFiles(ctx context.Context, storage *store.Store, contents *files.Dir, now time.Time) error {
	return sweepFilesAfter(ctx, storage, contents, now, unheldDelay)
}

func sweepFilesAfter(ctx context.Context, storage *store.Store, contents *files.Dir, now time.Time, delay time.Duration) error {
	before := now.Add(-delay)
	return errors.Join(
		storage.SweepFiles(ctx, now, before),
		contents.Clean(before, func() ([]string, error) { return storage.FileContents(ctx) }),
	)
}
