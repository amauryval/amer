package store

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// renamable refuses the rename of a table the program names: by a hook or a component's table.
func (s *Store) renamable(current *catalog, name string) error {
	if len(s.hooks[name]) > 0 {
		return &InUseError{Table: name}
	}
	instance := schema.Instance{Components: s.components()}
	for _, other := range slices.Sorted(maps.Keys(current.existing)) {
		if instance.Component(other) != "" && referringField(current.existing[other], name) != "" {
			return &InUseError{Table: name}
		}
	}
	return nil
}

// renameTable renames a table with its lists, its boxes, its rules and its indexes; SQLite rewrites the
// foreign keys referencing it.
func (s *Store) renameTable(ctx context.Context, rename schema.TableRename) error {
	names, err := readStrings(ctx, s.writer, "SELECT name FROM sqlite_schema")
	if err != nil {
		return fmt.Errorf("list the names: %w", err)
	}
	if err := execAll(ctx, s.writer, renameStatements(rename, names)...); err != nil {
		return fmt.Errorf("rename the table %q: %w", rename.From, err)
	}
	if err := renameRules(ctx, s.writer, rename); err != nil {
		return err
	}
	if err := renamePlace(ctx, s.writer, rename); err != nil {
		return err
	}
	current, err := resolveSchema(ctx, s.writer)
	if err != nil {
		return err
	}
	if err := moveLinks(ctx, s.writer, tableLinkMoves(current.schema, rename)); err != nil {
		return err
	}
	if err := syncLists(ctx, s.writer, current.schema, nil); err != nil {
		return err
	}
	if err := syncBoxes(ctx, s.writer, current.schema); err != nil {
		return err
	}
	return renameIndexes(ctx, s.writer, rename)
}

// renameStatements goes through a free name for a change of case, which SQLite refuses at once.
func renameStatements(rename schema.TableRename, names []string) []string {
	alter := func(from, to string) string { return "ALTER TABLE " + quote(from) + " RENAME TO " + quote(to) }
	if !strings.EqualFold(rename.From, rename.To) {
		return []string{alter(rename.From, rename.To)}
	}
	temporary := "rename_of_" + rename.From
	for slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, temporary) }) {
		temporary += "_"
	}
	return []string{alter(rename.From, temporary), alter(temporary, rename.To)}
}

func renameRules(ctx context.Context, conn *sql.Conn, rename schema.TableRename) error {
	kept, err := readLayers(ctx, conn)
	if err != nil {
		return err
	}
	kept.components.Rename(rename)
	kept.project.Rename(rename)
	return kept.write(ctx, conn)
}

// tableLinkMoves moves the link table of each list of the table renamed.
func tableLinkMoves(s *schema.Schema, rename schema.TableRename) []linkMovement {
	var moves []linkMovement
	for _, l := range declaredLinks(s) {
		if l.table == rename.To {
			moves = append(moves, linkMovement{from: schema.LinkTable(rename.From, l.field), to: l.name})
		}
	}
	return moves
}

func renameIndexes(ctx context.Context, conn *sql.Conn, rename schema.TableRename) error {
	indexes, err := readIndexes(ctx, conn, rename.To)
	if err != nil {
		return err
	}
	names, err := readStrings(ctx, conn, "SELECT name FROM sqlite_schema")
	if err != nil {
		return fmt.Errorf("list the names: %w", err)
	}
	if err := execAll(ctx, conn, schema.RenameIndexes(rename, indexes, names)...); err != nil {
		return fmt.Errorf("rename the indexes of %q: %w", rename.To, err)
	}
	return nil
}
