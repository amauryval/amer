package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/amauryval/amer/internal/schema"
)

// migrate applies the missing files of the components, then those of the project.
func (s *Store) migrate(ctx context.Context) error {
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
	if err != nil {
		return err
	}
	project, err := s.planProject(ctx)
	if err != nil || len(pending) == 0 && project.empty() {
		return err
	}
	return s.applyPending(ctx, pending, project)
}

func (s *Store) applyPending(ctx context.Context, pending []migration, project projectPlan) error {
	current, err := readSchemaVersion(ctx, s.writer)
	if err != nil {
		return err
	}
	added := len(pending) + len(project.pending)
	apply := func() error {
		var wrote string
		err := s.transaction(ctx, current+added, func(ctx context.Context) error {
			if err := s.applyComponentFiles(ctx, pending); err != nil {
				return err
			}
			return s.applyProject(ctx, project, &wrote)
		})
		if err != nil && wrote != "" {
			err = errors.Join(err, s.removeUnrecorded(ctx, wrote))
		}
		return err
	}
	// A database at version 0 holds no table yet; recording the structure in place changes none.
	if current == 0 || added == 0 || s.beforeFiles == nil {
		return apply()
	}
	return s.applyArchived(ctx, current, apply)
}

// applyComponentFiles applies the files of the components, unless they would leave a version of the
// API serving what is gone, or of another type.
func (s *Store) applyComponentFiles(ctx context.Context, pending []migration) error {
	main, named, err := readVersions(ctx, s.writer)
	if err != nil {
		return err
	}
	if len(main)+len(named) == 0 || len(pending) == 0 {
		return s.applyFiles(ctx, pending)
	}
	before, err := resolveSchema(ctx, s.writer)
	if err != nil {
		return err
	}
	if err := s.applyFiles(ctx, pending); err != nil {
		return err
	}
	after, err := resolveSchema(ctx, s.writer)
	if err != nil {
		return err
	}
	if err := schema.CheckServed(before.schema, after.schema, nil); err != nil {
		return fmt.Errorf("the files of the components, which the versions must first let go of under "+
			"the former binary: %w", err)
	}
	return nil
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

// applyArchived undoes the archive when the files are undone: a start failing again and again would
// otherwise push out the older ones.
func (s *Store) applyArchived(ctx context.Context, current int, apply func() error) error {
	undo, err := s.beforeFiles(ctx, func(ctx context.Context, path string) error {
		return snapshotFile(ctx, s.path, path)
	})
	if err != nil {
		return fmt.Errorf("archive before the files: %w", err)
	}
	err = apply()
	if err == nil {
		return nil
	}
	// An error may also follow the commit: the archive then stays.
	left, readErr := readSchemaVersion(context.WithoutCancel(ctx), s.writer)
	if readErr == nil && left == current {
		err = errors.Join(err, undo())
	}
	return err
}
