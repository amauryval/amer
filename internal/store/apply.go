package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/amauryval/amer/internal/schema"
)

// scriptPoint is the savepoint a script is run again from.
const scriptPoint = "_amer_script"

// step is one set of statements and rules put in place: a component file, or a change.
type step struct {
	component  string // "" for a change of the administrator
	statements []string
	block      *schema.Block
	apiRename  *schema.APIRename // made once the versions the block says are written
}

// transaction runs apply with the foreign keys off, checked before the commit of the version.
func (s *Store) transaction(ctx context.Context, version int, apply func(context.Context) error) (err error) {
	if _, err := s.writer.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("switch the foreign keys off: %w", err)
	}
	defer func() {
		err = errors.Join(err, s.restoreSettings())
	}()
	if _, err := s.writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return fmt.Errorf("begin the change of the schema: %w", err)
	}
	if err := s.guard.install(s.writer); err != nil {
		rollback(s.writer)
		return err
	}
	defer func() { err = errors.Join(err, s.guard.remove(s.writer)) }()
	if err := s.checkAndSeal(ctx, version, apply); err != nil {
		rollback(s.writer)
		return err
	}
	return nil
}

func (s *Store) checkAndSeal(ctx context.Context, version int, apply func(context.Context) error) error {
	if err := apply(ctx); err != nil {
		return err
	}
	if err := checkForeignKeys(ctx, s.writer); err != nil {
		return err
	}
	if err := checkColumns(ctx, s.writer); err != nil {
		return err
	}
	return s.seal(ctx, version)
}

func (s *Store) restoreSettings() error {
	for _, setting := range writerSettings {
		if _, err := s.writer.ExecContext(context.Background(), "PRAGMA "+setting); err != nil {
			return fmt.Errorf("set %s again: %w", setting, err)
		}
	}
	return nil
}

// applyStep runs one step, keeps its rules, then brings the lists to the tables it leaves.
func (s *Store) applyStep(ctx context.Context, next step) error {
	// The indexes of the file columns stand in the way of a column dropped or a table rebuilt.
	if err := dropFileIndexes(ctx, s.writer); err != nil {
		return err
	}
	before, err := takeSnapshot(ctx, s.writer)
	if err != nil {
		return err
	}
	moved, renamed, err := keepRelations(ctx, s.writer, next.block.ListRenames())
	if err != nil {
		return err
	}
	for _, statement := range next.statements {
		if err := s.runScript(ctx, statement); err != nil {
			return err
		}
	}
	after, err := takeSnapshot(ctx, s.writer)
	if err != nil {
		return err
	}
	if err := checkNames(s.series, next.component, before, after); err != nil {
		return err
	}
	if err := checkActions(ctx, s.writer); err != nil {
		return err
	}
	gone := disappeared(before.tables, after.tables)
	current, err := s.keepRules(ctx, next, gone)
	if err != nil {
		return err
	}
	if err := forgetPlaces(ctx, s.writer, gone); err != nil {
		return err
	}
	if err := renameLists(ctx, s.writer, current, renamed, gone); err != nil {
		return err
	}
	if err := syncLists(ctx, s.writer, current, gone); err != nil {
		return err
	}
	if err := fillLists(ctx, s.writer, current, moved); err != nil {
		return err
	}
	if err := writeVersions(ctx, s.writer, next.block.Versions()); err != nil {
		return err
	}
	if next.apiRename != nil {
		if err := renameAPI(ctx, s.writer, *next.apiRename); err != nil {
			return err
		}
	}
	if err := indexFileColumns(ctx, s.writer, current); err != nil {
		return err
	}
	return syncBoxes(ctx, s.writer, current)
}

// keepRules writes the rules the step leaves and returns the schema they make of the tables.
func (s *Store) keepRules(ctx context.Context, next step, gone []string) (*schema.Schema, error) {
	kept, err := readLayers(ctx, s.writer)
	if err != nil {
		return nil, err
	}
	kept.apply(next.component, gone, next.block)
	if err := kept.write(ctx, s.writer); err != nil {
		return nil, err
	}
	current, err := resolveSchema(ctx, s.writer)
	if err != nil {
		return nil, err
	}
	return current.schema, nil
}

// runScript runs the script of a step. A column dropped under the triggers of its box index takes
// them with it, the script then being run again.
func (s *Store) runScript(ctx context.Context, script string) error {
	for {
		if err := execAll(ctx, s.writer, "SAVEPOINT "+scriptPoint); err != nil {
			return err
		}
		_, err := s.writer.ExecContext(ctx, script)
		if s.guard.rolledBack {
			return errors.Join(errors.New("a migration must not end its transaction"), err)
		}
		if err == nil {
			return execAll(ctx, s.writer, "RELEASE "+scriptPoint)
		}
		box := boxInTheWay(err)
		if box == "" {
			return err
		}
		if failed := execAll(ctx, s.writer, "ROLLBACK TO "+scriptPoint, "RELEASE "+scriptPoint); failed != nil {
			return errors.Join(err, failed)
		}
		if dropped, failed := dropBoxTriggers(ctx, s.writer, box); failed != nil || dropped == 0 {
			return errors.Join(err, failed)
		}
	}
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
		return fmt.Errorf("commit the schema: %w", err)
	}
	return nil
}
