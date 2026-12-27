package store

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// migrate applies the missing files of the components.
func (s *Store) migrate(ctx context.Context, dir string) error {
	if err := initMeta(ctx, s.writer); err != nil {
		return err
	}
	if err := checkFingerprint(ctx, s.writer); err != nil {
		return err
	}
	done, err := readApplied(ctx, s.writer)
	if err != nil {
		return err
	}
	pending, err := pendingMigrations(s.series, done)
	if err != nil || len(pending) == 0 {
		return err
	}
	current, err := readSchemaVersion(ctx, s.writer)
	if err != nil {
		return err
	}
	apply := func() error {
		return s.transaction(ctx, current+len(pending), func(ctx context.Context) error {
			return s.applyFiles(ctx, pending)
		})
	}
	// A database at version 0 holds no table yet.
	if current == 0 {
		return apply()
	}
	return s.applyBackedUp(ctx, dir, current, apply)
}

func (s *Store) applyFiles(ctx context.Context, pending []migration) error {
	for _, m := range pending {
		err := s.applyStep(ctx, step{component: m.component, statements: []string{m.script}, block: m.block})
		if err == nil {
			err = recordMigration(ctx, s.writer, m)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", m, err)
		}
	}
	return nil
}

// applyBackedUp removes the copy when the files are undone: a start failing again and again would
// otherwise push out the older copies.
func (s *Store) applyBackedUp(ctx context.Context, dir string, current int, apply func() error) error {
	copied, err := backup(ctx, s.writer, dir, current)
	if err != nil {
		return err
	}
	err = apply()
	if err == nil {
		return nil
	}
	// An error may also follow the commit: the copy then stays.
	left, readErr := readSchemaVersion(context.WithoutCancel(ctx), s.writer)
	if readErr == nil && left == current {
		err = errors.Join(err, os.Remove(copied))
	}
	return err
}
