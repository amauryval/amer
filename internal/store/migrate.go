package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
)

// migrate applies the missing migrations and returns all of them.
func (s *Store) migrate(ctx context.Context, dir string, series []Series) ([]migration, error) {
	if err := initMeta(ctx, s.writer); err != nil {
		return nil, err
	}
	if err := checkFingerprint(ctx, s.writer); err != nil {
		return nil, err
	}
	done, err := readApplied(ctx, s.writer)
	if err != nil {
		return nil, err
	}
	all, pending, err := planMigrations(series, done)
	if err != nil || len(pending) == 0 {
		return all, err
	}
	run := &upgrade{series: series, all: all, pending: pending, version: len(done) + len(pending)}
	if len(done) == 0 {
		return all, s.applyUnchecked(ctx, run)
	}
	return all, s.applyBackedUp(ctx, dir, run)
}

// upgrade is one application of the missing migrations.
type upgrade struct {
	series       []Series
	all, pending []migration
	version      int
}

// applyBackedUp removes the copy when the migrations are undone: a start failing again and again would
// otherwise push out the older copies.
func (s *Store) applyBackedUp(ctx context.Context, dir string, run *upgrade) error {
	current, err := readSchemaVersion(ctx, s.writer)
	if err != nil {
		return err
	}
	copied, err := backup(ctx, s.writer, dir, current)
	if err != nil {
		return err
	}
	err = s.applyUnchecked(ctx, run)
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
func (s *Store) applyUnchecked(ctx context.Context, run *upgrade) (err error) {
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
	if err := s.apply(ctx, run); err != nil {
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

func (s *Store) apply(ctx context.Context, run *upgrade) error {
	included := map[migrationKey]bool{}
	for _, m := range run.all {
		included[m.key()] = true
	}
	for _, m := range run.pending {
		delete(included, m.key())
	}
	for _, m := range run.pending {
		included[m.key()] = true
		if err := s.applyOne(ctx, run, m, included); err != nil {
			return fmt.Errorf("%s: %w", m, err)
		}
	}
	if err := checkForeignKeys(ctx, s.writer); err != nil {
		return err
	}
	if err := checkColumns(ctx, s.writer); err != nil {
		return err
	}
	return s.seal(ctx, run.version)
}

// applyOne runs one migration, then holds the rules against the tables it leaves.
func (s *Store) applyOne(ctx context.Context, run *upgrade, m migration, included map[migrationKey]bool) error {
	before, err := takeSnapshot(ctx, s.writer)
	if err != nil {
		return err
	}
	moved, renamed, err := keepRelations(ctx, s.writer, m.block.ListRenames())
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
	if err := checkNames(run.series, m.component, before, after); err != nil {
		return err
	}
	if err := checkActions(ctx, s.writer); err != nil {
		return err
	}
	if err := recordMigration(ctx, s.writer, m); err != nil {
		return err
	}
	gone := disappeared(before.tables, after.tables)
	if err := recordDropped(ctx, s.writer, m, gone); err != nil {
		return err
	}
	current, err := resolveSchema(ctx, s.writer, run.all, included)
	if err != nil {
		return err
	}
	if err := renameLists(ctx, s.writer, current.schema, renamed, gone); err != nil {
		return err
	}
	if err := syncLists(ctx, s.writer, current.schema, gone); err != nil {
		return err
	}
	return fillLists(ctx, s.writer, current.schema, moved)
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
