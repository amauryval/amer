package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// directoryState is a directory of migrations holding exactly those applied.
type directoryState struct {
	all  []migration
	done []applied
}

// inStep reads the directory, refused when it no longer holds what was applied, or holds more.
func (s *Store) inStep(ctx context.Context) (directoryState, error) {
	done, err := readApplied(ctx, s.writer)
	if err != nil {
		return directoryState{}, err
	}
	series, err := s.currentSeries()
	if err != nil {
		return directoryState{}, err
	}
	all, pending, err := planMigrations(series, done)
	if err != nil {
		return directoryState{}, err
	}
	if len(pending) > 0 {
		return directoryState{}, changedFile(fileName(pending[0].number, pending[0].title),
			fmt.Errorf("%s: in the directory but never applied", pending[0]))
	}
	return directoryState{all: all, done: done}, nil
}

// applyChange writes the migration, then applies it as those of a start; undone, it leaves no file.
func (s *Store) applyChange(ctx context.Context, directory directoryState, planned SchemaPlan) (
	version int, err error,
) {
	if err := checkFingerprint(ctx, s.writer); err != nil {
		return 0, err
	}
	done := directory.done
	name := nextName(done, planned.title)
	if err := writeMigration(s.dir, name, planned.SQL); err != nil {
		return 0, err
	}
	committed := false
	defer func() {
		if !committed {
			err = errors.Join(err, os.Remove(filepath.Join(s.dir, name)))
		}
	}()
	next, err := readMigration(Series{Files: os.DirFS(s.dir)}, name)
	if err != nil {
		return 0, err
	}
	series, err := s.currentSeries()
	if err != nil {
		return 0, err
	}
	run := &upgrade{series: series, all: append(directory.all, next), pending: []migration{next},
		version: len(done) + 1}
	err = errors.Join(s.applyUnchecked(ctx, run), s.guard.install(s.writer))
	// An error may also follow the commit: the file then stays.
	left, readErr := readSchemaVersion(ctx, s.writer)
	committed = readErr != nil || left == run.version
	if !committed {
		return 0, err
	}
	loaded, loadErr := loadCatalog(ctx, s.writer, run.all)
	if loadErr != nil {
		return 0, errors.Join(err, loadErr)
	}
	s.catalog.Store(loaded)
	if err != nil {
		s.logger.Error("after a change of the schema", "migration", name, "error", err)
	}
	return loaded.version, nil
}

func nextName(done []applied, title string) string {
	last := 0
	for _, a := range done {
		if a.Component == "" {
			last = max(last, a.Number)
		}
	}
	return fileName(last+1, title)
}
