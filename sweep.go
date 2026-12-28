package amer

import (
	"context"
	"errors"
	"fmt"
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

// keepFiles opens the directory of the contents and cleans it now, then every hour. stop ends the
// cleaning, waits for it and closes the directory.
func keepFiles(ctx context.Context, storage *store.Store, workDir string, logger *slog.Logger) (
	contents *files.Dir, stop func() error, err error,
) {
	if contents, err = files.Open(workDir); err != nil {
		return nil, nil, fmt.Errorf("open the files: %w", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	var sweeping sync.WaitGroup
	sweeping.Go(func() { sweepUntilDone(ctx, storage, contents, logger) })
	return contents, func() error {
		cancel()
		sweeping.Wait()
		return contents.Close()
	}, nil
}

func sweepUntilDone(ctx context.Context, storage *store.Store, contents *files.Dir, logger *slog.Logger) {
	ticker := time.NewTicker(sweepEvery)
	defer ticker.Stop()
	for {
		if err := sweepFiles(ctx, storage, contents, time.Now()); err != nil && ctx.Err() == nil {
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
	before := now.Add(-unheldDelay)
	return errors.Join(
		storage.SweepFiles(ctx, now, before),
		contents.Clean(before, func() ([]string, error) { return storage.FileContents(ctx) }),
	)
}
