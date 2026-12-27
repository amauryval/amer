package store

import (
	"context"
	"errors"
	"fmt"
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
	if len(done) > 0 {
		version, err := readSchemaVersion(ctx, s.writer)
		if err != nil {
			return err
		}
		if err := backup(ctx, s.writer, dir, version); err != nil {
			return err
		}
	}
	return s.applyUnchecked(ctx, series, pending, len(done)+len(pending))
}

// applyUnchecked applies the migrations with the foreign keys off, checked before the commit.
func (s *Store) applyUnchecked(ctx context.Context, series []Series, pending []migration, version int) (err error) {
	if _, err := s.writer.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("switch the foreign keys off: %w", err)
	}
	defer func() {
		if _, onErr := s.writer.ExecContext(context.Background(), "PRAGMA foreign_keys = ON"); onErr != nil {
			err = errors.Join(err, fmt.Errorf("switch the foreign keys on: %w", onErr))
		}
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
