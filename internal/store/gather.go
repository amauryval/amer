package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// GatherMigrations puts in one file the migrations from the one named to the latest, their steps in
// order, files and records together, and returns its name. They must be applied by no other instance.
func (s *Store) GatherMigrations(ctx context.Context, from string) (string, error) {
	if s.migrations.Writer == nil {
		return "", ErrNotWritable
	}
	var name string
	var failure error
	err := s.onWriter(ctx, func(ctx context.Context) {
		name, failure = s.gatherMigrations(ctx, from)
	})
	return name, errors.Join(err, failure)
}

func (s *Store) gatherMigrations(ctx context.Context, from string) (string, error) {
	done, err := readChanges(ctx, s.writer)
	if err != nil {
		return "", err
	}
	at := slices.IndexFunc(done, func(c appliedChange) bool { return c.name == from })
	if at < 0 {
		return "", ErrNotFound
	}
	gathered := done[at:]
	if len(gathered) == 1 {
		return from, nil
	}
	if err := checkFingerprint(ctx, s.writer); err != nil {
		return "", err
	}
	if s.migrations.Files == nil {
		return "", ErrNotWritable
	}
	for _, migration := range gathered {
		content, err := fs.ReadFile(s.migrations.Files, migration.name)
		if err != nil {
			return "", refused(migration.name, "%w", err)
		}
		if string(content) != migration.script {
			return "", refused(migration.name, "modified since it was applied")
		}
	}
	whole := gatheredChange(gathered)
	if whole.name != from {
		if _, err := fs.Stat(s.migrations.Files, whole.name); !errors.Is(err, fs.ErrNotExist) {
			if err != nil {
				return "", refused(whole.name, "%w", err)
			}
			return "", refused(whole.name, "the destination already exists")
		}
	}
	version := s.catalog.Load().version
	replaced := false
	err = s.transaction(ctx, version, func(ctx context.Context) error {
		if _, err := s.writer.ExecContext(ctx, "DELETE FROM _changes_applied WHERE name >= ?", from); err != nil {
			return fmt.Errorf("forget the migrations gathered: %w", err)
		}
		if err := recordChange(ctx, s.writer, whole); err != nil {
			return err
		}
		replaced = true
		return s.migrations.Writer.Replace(namesOf(gathered), whole.name, []byte(whole.script))
	})
	if err != nil && replaced {
		err = errors.Join(err, s.putBack(ctx, whole.name, gathered))
	}
	return whole.name, errors.Join(err, s.guard.install(s.writer))
}

// gatheredChange is the one file of several, named at the time of the first of them.
func gatheredChange(gathered []appliedChange) appliedChange {
	first := gathered[0].name
	suffix := "_change.sql"
	if strings.HasSuffix(first, startSuffix) {
		suffix = startSuffix
	}
	stamp, _, _ := strings.Cut(first, "_")
	var scripts, opened []string
	for _, c := range gathered {
		scripts = append(scripts, strings.TrimRight(c.script, "\n")+"\n")
		opened = append(opened, c.opened...)
	}
	return newChange(stamp+suffix, strings.Join(scripts, stepSeparator+"\n"), MigrationFromAdmin, slices.Compact(slices.Sorted(slices.Values(opened))))
}

func namesOf(changes []appliedChange) []string {
	names := make([]string, len(changes))
	for i, c := range changes {
		names[i] = c.name
	}
	return names
}

// putBack restores the files of a gathering that was not committed.
func (s *Store) putBack(ctx context.Context, whole string, gathered []appliedChange) error {
	var kept int
	err := s.writer.QueryRowContext(ctx, "SELECT count(*) FROM _changes_applied WHERE name = ?",
		gathered[len(gathered)-1].name).Scan(&kept)
	if err != nil || kept == 0 {
		return err
	}
	if err := s.migrations.Writer.Remove(whole); err != nil {
		return err
	}
	for _, c := range gathered {
		if err := s.migrations.Writer.Write(c.name, []byte(c.script)); err != nil {
			return fmt.Errorf("put back %s: %w", c.name, err)
		}
	}
	return nil
}
