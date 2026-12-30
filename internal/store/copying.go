package store

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// copyRemovals bounds the tries of a removal that other changes of the schema get ahead of.
const copyRemovals = 10

// markCopy keeps, in the transaction of a change, the table a copy is filling.
func (s *Store) markCopy(ctx context.Context, change SchemaChange) error {
	switch {
	case !change.Copy:
		return nil
	case change.Drop:
		return writeMeta(ctx, s.writer, metaCopy, "")
	default:
		return writeMeta(ctx, s.writer, metaCopy, change.Table)
	}
}

// EndCopy says the table of the copy is whole: it stays.
func (s *Store) EndCopy(ctx context.Context) error {
	return s.Write(ctx, func(tx *Tx) error {
		_, err := tx.exec("UPDATE _meta SET value = '' WHERE key = ?", metaCopy)
		return err
	})
}

// RemoveUnfinishedCopy drops the table of a copy that did not end, and does nothing without one.
func (s *Store) RemoveUnfinishedCopy(ctx context.Context) error {
	var err error
	for range copyRemovals {
		var conflict *SchemaConflictError
		if err = s.removeCopy(ctx); !errors.As(err, &conflict) {
			return err
		}
	}
	return err
}

func (s *Store) removeCopy(ctx context.Context) error {
	var name string
	if err := s.readers.QueryRowContext(ctx, "SELECT value FROM _meta WHERE key = ?", metaCopy).Scan(&name); err != nil {
		return err
	}
	if name == "" {
		return nil
	}
	current := s.catalog.Load()
	if current.tables[name] == nil {
		return s.EndCopy(ctx)
	}
	_, err := s.Change(ctx, SchemaChange{Version: current.version, Copy: true,
		Change: schema.Change{Table: name, Drop: true}})
	return err
}

// refuseCopied refuses what would change the definition of the table a copy is filling, or keep the
// copy from removing it.
func refuseCopied(ctx context.Context, db querier, change SchemaChange, effect *schema.Effect) error {
	copied, err := readMeta(ctx, db, metaCopy)
	if err != nil || copied == "" || change.Copy || !reaches(change.Change, effect, copied) {
		return err
	}
	return &InUseError{Table: copied}
}

// reaches reports whether a change is one the table being copied cannot take.
func reaches(change schema.Change, effect *schema.Effect, copied string) bool {
	switch {
	case change.API != nil:
		return change.API.Put != nil && slices.ContainsFunc(change.API.Put.Tables,
			func(served schema.VersionTable) bool { return served.Table == copied })
	case strings.EqualFold(change.Table, copied):
		return !effect.Empty()
	case effect.Rename != nil && effect.Rename.From == copied:
		return true
	default:
		return change.Put != nil && slices.ContainsFunc(change.Put.Fields,
			func(field schema.FieldDefinition) bool { return field.Table == copied })
	}
}
