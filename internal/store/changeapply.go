package store

import (
	"context"
	"errors"

	"github.com/amauryval/amer/internal/schema"
)

// applyChange applies an effect in one transaction, then puts the catalog it leaves in place.
func (s *Store) applyChange(ctx context.Context, change SchemaChange, effect *schema.Effect, loses bool) (int, error) {
	current := s.catalog.Load()
	version := current.version + 1
	var wrote string
	err := s.transaction(ctx, version, func(ctx context.Context) error {
		next := step{statements: effect.Statements, block: effect.Block, apiRename: effect.APIRename}
		if err := s.applyStep(ctx, next); err != nil {
			return err
		}
		if effect.Rename != nil {
			if err := s.renameTable(ctx, *effect.Rename); err != nil {
				return err
			}
		}
		if err := s.markCopy(ctx, change); err != nil {
			return err
		}
		if !s.recording {
			return nil
		}
		return s.keepChange(ctx, madeChange{change: change.Change, effect: effect, loses: loses, from: current}, &wrote)
	})
	if err != nil && wrote != "" {
		err = errors.Join(err, s.removeUnrecorded(ctx, wrote))
	}
	return s.reload(ctx, version, err)
}

// reload puts in place the catalog of the version a change aimed at, when it was committed.
func (s *Store) reload(ctx context.Context, version int, err error) (int, error) {
	err = errors.Join(err, s.guard.install(s.writer))
	// An error may also follow the commit: the change is then in place.
	left, readErr := readSchemaVersion(ctx, s.writer)
	if readErr == nil && left != version {
		return 0, err
	}
	loaded, loadErr := loadCatalog(ctx, s.writer)
	if loadErr != nil {
		return 0, errors.Join(err, loadErr)
	}
	s.catalog.Store(loaded)
	if err != nil {
		s.logger.Error("after a change of the schema", "version", version, "error", err)
	}
	return loaded.version, nil
}
