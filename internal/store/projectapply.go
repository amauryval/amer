package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// applyProject applies the files pending, in the transaction under way.
func (s *Store) applyProject(ctx context.Context, plan projectPlan, wrote *string) error {
	if err := s.applyBaseline(ctx, plan, wrote); err != nil {
		return err
	}
	for _, file := range plan.pending {
		opened, err := s.applyFile(ctx, file)
		if err != nil {
			return err
		}
		if len(opened) > 0 {
			s.logger.Warn("A migration opens to the public", "migration", file.name, "opened", opened)
		}
		if err := recordChange(ctx, s.writer, newChange(file.name, file.script, MigrationFromFile, opened)); err != nil {
			return err
		}
	}
	return nil
}

// applyFile runs the steps of a file and returns what it opened to the public.
func (s *Store) applyFile(ctx context.Context, file projectFile) ([]string, error) {
	before, err := s.describeState(ctx)
	if err != nil {
		return nil, err
	}
	opened := []string{}
	for i, next := range file.steps {
		after, err := s.applyProjectStep(ctx, before, next)
		if err != nil {
			return nil, refused(file.name, "step %d: %w", i+1, err)
		}
		opened = append(opened, newlyOpened(before.schema, after.schema, next.rename)...)
		before = after
	}
	return opened, nil
}

// applyProjectStep applies one step on the state given and returns the one it leaves.
func (s *Store) applyProjectStep(ctx context.Context, before *catalog, next projectStep) (*catalog, error) {
	if err := s.checkLosses(ctx, next); err != nil {
		return nil, err
	}
	if next.rename != nil {
		if err := s.checkFileRename(before, *next.rename); err != nil {
			return nil, err
		}
	}
	err := s.applyStep(ctx, step{statements: []string{next.script}, block: next.block,
		apiRename: next.apiRename})
	if err != nil {
		return nil, s.explain(ctx, err)
	}
	if next.rename != nil {
		if err := s.renameTable(ctx, *next.rename); err != nil {
			return nil, err
		}
	}
	after, err := s.describeState(ctx)
	if err != nil {
		return nil, err
	}
	return after, s.guardStep(ctx, before, after, next.rename)
}

// checkLosses runs the counts of a step, which may only read, and refuses a loss it does not accept.
func (s *Store) checkLosses(ctx context.Context, next projectStep) (err error) {
	if len(next.counts) == 0 {
		return nil
	}
	if err := execAll(ctx, s.writer, "PRAGMA query_only = 1"); err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, execAll(ctx, s.writer, "PRAGMA query_only = 0"))
	}()
	lost := SchemaPlan{Lost: map[string]int{}}
	err = count(ctx, s.writer, &schema.Effect{Lost: next.counts}, &lost)
	if s.guard.rolledBack {
		return errors.Join(errors.New("a count must not end the transaction"), err)
	}
	if err != nil || next.acceptLoss {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(lost.Lost)) {
		if n := lost.Lost[name]; n > 0 {
			return fmt.Errorf("%d records would lose a value of %q and the step does not accept it", n, name)
		}
	}
	return nil
}

// checkFileRename refuses of a file the rename a change of the administrator is refused.
func (s *Store) checkFileRename(before *catalog, rename schema.TableRename) error {
	in := schema.Instance{Tables: before.existing, Components: s.components()}
	if err := schema.CheckRename(in, rename); err != nil {
		return err
	}
	return s.renamable(before, rename.From)
}
