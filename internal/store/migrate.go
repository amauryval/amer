package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
)

func (s *Store) migrate(ctx context.Context, dir string, series []Series) error {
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
	pending, err := planMigrations(series, done)
	if err != nil || len(pending) == 0 {
		return err
	}
	version := len(done) + len(pending)
	if len(done) == 0 {
		return s.applyUnchecked(ctx, series, pending, version)
	}
	return s.applyBackedUp(ctx, dir, series, pending, version)
}

// applyBackedUp removes the copy when the migrations are undone: a start failing again and again would
// otherwise push out the older copies.
func (s *Store) applyBackedUp(ctx context.Context, dir string, series []Series, pending []migration, version int) error {
	current, err := readSchemaVersion(ctx, s.writer)
	if err != nil {
		return err
	}
	copied, err := backup(ctx, s.writer, dir, current)
	if err != nil {
		return err
	}
	err = s.applyUnchecked(ctx, series, pending, version)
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

// applyUnchecked applies the migrations with the foreign keys off, checked before the commit.
func (s *Store) applyUnchecked(ctx context.Context, series []Series, pending []migration, version int) (err error) {
	if _, err := s.writer.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("switch the foreign keys off: %w", err)
	}
	defer func() {
		err = errors.Join(err, s.restoreSettings())
	}()
	if _, err := s.writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return fmt.Errorf("begin the migrations: %w", err)
	}
	if err := s.guard.install(s.writer); err != nil {
		rollback(s.writer)
		return err
	}
	defer func() { err = errors.Join(err, s.guard.remove(s.writer)) }()
	if err := s.apply(ctx, series, pending, version); err != nil {
		rollback(s.writer)
		return err
	}
	return nil
}

func (s *Store) restoreSettings() error {
	for _, setting := range writerSettings {
		if _, err := s.writer.ExecContext(context.Background(), "PRAGMA "+setting); err != nil {
			return fmt.Errorf("set %s again: %w", setting, err)
		}
	}
	return nil
}

func (s *Store) apply(ctx context.Context, series []Series, pending []migration, version int) error {
	for _, m := range pending {
		if err := s.applyOne(ctx, series, m); err != nil {
			return fmt.Errorf("%s: %w", m, err)
		}
	}
	if err := checkForeignKeys(ctx, s.writer); err != nil {
		return err
	}
	if err := checkColumns(ctx, s.writer); err != nil {
		return err
	}
	return s.seal(ctx, version)
}

func (s *Store) applyOne(ctx context.Context, series []Series, m migration) error {
	before, err := takeSnapshot(ctx, s.writer)
	if err != nil {
		return err
	}
	if err := s.runScript(ctx, m.script); err != nil {
		return err
	}
	after, err := takeSnapshot(ctx, s.writer)
	if err != nil {
		return err
	}
	if err := checkNames(series, m.component, before, after); err != nil {
		return err
	}
	return recordMigration(ctx, s.writer, m)
}

func (s *Store) runScript(ctx context.Context, script string) error {
	_, err := s.writer.ExecContext(ctx, script)
	if s.guard.rolledBack {
		return errors.Join(errors.New("a migration must not end its transaction"), err)
	}
	return err
}

func (s *Store) seal(ctx context.Context, version int) error {
	fingerprint, err := schemaFingerprint(ctx, s.writer)
	if err != nil {
		return err
	}
	if err := writeMeta(ctx, s.writer, metaVersion, strconv.Itoa(version)); err != nil {
		return err
	}
	if err := writeMeta(ctx, s.writer, metaFingerprint, fingerprint); err != nil {
		return err
	}
	if err := s.guard.commit(ctx, s.writer); err != nil {
		return fmt.Errorf("commit the migrations: %w", err)
	}
	return nil
}
