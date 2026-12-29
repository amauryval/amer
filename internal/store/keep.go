package store

import (
	"context"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

// madeChange is a change of the administrator applied and not committed yet.
type madeChange struct {
	change schema.Change
	effect *schema.Effect
	loses  bool
	from   *catalog // what it was made from
}

// keepChange records the change with the file making it again, written where migrations are.
func (s *Store) keepChange(ctx context.Context, made madeChange, wrote *string) error {
	script, err := scriptOf(made.effect, made.loses)
	if err != nil {
		return err
	}
	after, err := resolveSchema(ctx, s.writer)
	if err != nil {
		return err
	}
	name, err := s.nextName(ctx, titleOf(made))
	if err != nil {
		return err
	}
	opened := newlyOpened(made.from.schema, after.schema, made.effect.Rename)
	if err := recordChange(ctx, s.writer, newChange(name, script, MigrationFromAdmin, opened)); err != nil {
		return err
	}
	if s.migrations.Writer == nil {
		return nil
	}
	*wrote = name
	return s.migrations.Writer.Write(name, []byte(script))
}

// scriptOf writes the effect of a change as the step that makes it again.
func scriptOf(effect *schema.Effect, loses bool) (string, error) {
	var rules string
	if effect.Block != nil {
		var err error
		if rules, err = effect.Block.Encode(); err != nil {
			return "", err
		}
	}
	return encodeStep(effect.Statements, rules,
		projectStep{rename: effect.Rename, apiRename: effect.APIRename, counts: effect.Lost,
			acceptLoss: loses})
}

// nextName names a migration after now, or after the last one known: no two have the same time.
func (s *Store) nextName(ctx context.Context, title string) (string, error) {
	var names []string
	if s.migrations.given() {
		var err error
		if names, err = s.migrations.names(); err != nil {
			return "", err
		}
	}
	done, err := readChanges(ctx, s.writer)
	if err != nil {
		return "", err
	}
	for _, c := range done {
		names = append(names, c.name)
	}
	at := time.Now().UTC().Truncate(time.Second)
	for _, name := range names {
		taken, err := timeOf(name)
		if err == nil && !taken.Before(at) {
			at = taken.Add(time.Second)
		}
	}
	return at.Format(nameTime) + "_" + title + ".sql", nil
}
