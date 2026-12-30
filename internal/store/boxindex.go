package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// boxMove starts the name of a box index being renamed; it ends without the point of the others.
const boxMove = schema.BoxPrefix + "moved"

// The events of the triggers keeping a box index, each ending the name of its trigger.
var boxEvents = []string{"insert", "update", "delete"}

var (
	// SQLite names the trigger a column dropped would break.
	droppedUnderBox = regexp.MustCompile(`error in trigger (` + schema.BoxPrefix + `.*\.)(?:insert|update) after drop column`)
	// The column a trigger reads, as SQLite keeps it through the renames.
	boxColumn = regexp.MustCompile(schema.BoxFunction + `\(new\.("(?:[^"]|"")*")\)`)
)

// boxIndex is the R*Tree of one geometry field.
type boxIndex struct{ name, table, field string }

// syncBoxes brings the box indexes to the geometry fields. One whose triggers stayed in place is in
// step with its column and kept, under the name of its table and field; any other is filled again.
func syncBoxes(ctx context.Context, conn *sql.Conn, s *schema.Schema) error {
	kept, err := keptBoxes(ctx, conn, s)
	if err != nil {
		return fmt.Errorf("read the box indexes: %w", err)
	}
	if _, err := dropBoxTriggers(ctx, conn, ""); err != nil {
		return err
	}
	if err := dropBoxes(ctx, conn, kept); err != nil {
		return err
	}
	if err := renameBoxes(ctx, conn, kept); err != nil {
		return err
	}
	for _, box := range declaredBoxes(s) {
		if _, found := kept[box.name]; !found {
			if err := fillBox(ctx, conn, box); err != nil {
				return fmt.Errorf("index %s.%s: %w", box.table, box.field, err)
			}
		}
		if err := execAll(ctx, conn, boxTriggers(box)...); err != nil {
			return fmt.Errorf("keep the index of %s.%s: %w", box.table, box.field, err)
		}
	}
	return nil
}

func declaredBoxes(s *schema.Schema) []boxIndex {
	var boxes []boxIndex
	for _, table := range slices.Sorted(maps.Keys(s.Tables)) {
		for _, field := range s.Tables[table].Fields {
			if field.Type == schema.Geometry {
				boxes = append(boxes, boxIndex{schema.BoxTable(table, field.Name), table, field.Name})
			}
		}
	}
	return boxes
}

// keptBoxes gives, by the name it is to have, the index in place holding each geometry field.
func keptBoxes(ctx context.Context, conn *sql.Conn, s *schema.Schema) (map[string]string, error) {
	held, err := heldBoxes(ctx, conn)
	if err != nil {
		return nil, err
	}
	kept := map[string]string{}
	for _, box := range declaredBoxes(s) {
		if name, found := held[columnKey(box.table, box.field)]; found {
			kept[box.name] = name
		}
	}
	return kept, nil
}

func columnKey(table, column string) string {
	return strings.ToLower(table + "\x00" + column)
}

// heldBoxes gives the index of each column whose three triggers are in place.
func heldBoxes(ctx context.Context, conn *sql.Conn) (held map[string]string, err error) {
	rows, err := conn.QueryContext(ctx, `SELECT name, tbl_name, sql FROM sqlite_schema
		WHERE type = 'trigger' AND substr(name, 1, 5) = ?`, schema.BoxPrefix)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	triggers, columns := map[[2]string]int{}, map[string]string{}
	for rows.Next() {
		var name, table, statement string
		if err := rows.Scan(&name, &table, &statement); err != nil {
			return nil, err
		}
		box := name[:strings.LastIndex(name, ".")+1]
		triggers[[2]string{box, table}]++
		if found := boxColumn.FindStringSubmatch(statement); found != nil && name == box+boxEvents[0] {
			columns[box] = strings.ReplaceAll(found[1][1:len(found[1])-1], `""`, `"`)
		}
	}
	held = map[string]string{}
	for key, count := range triggers {
		if column, read := columns[key[0]]; read && count == len(boxEvents) {
			held[columnKey(key[1], column)] = key[0]
		}
	}
	return held, rows.Err()
}

// boxInTheWay names the index whose triggers made a script fail, "" for another failure.
func boxInTheWay(failure error) string {
	if found := droppedUnderBox.FindStringSubmatch(failure.Error()); found != nil {
		return found[1]
	}
	return ""
}

// dropBoxTriggers drops the triggers of an index, of them all when box is "", and counts them.
func dropBoxTriggers(ctx context.Context, conn *sql.Conn, box string) (int, error) {
	names, err := readStrings(ctx, conn, `SELECT name FROM sqlite_schema WHERE type = 'trigger'
		AND substr(name, 1, 5) = ?1 AND (?2 = '' OR substr(name, 1, length(?2)) = ?2)`, schema.BoxPrefix, box)
	if err != nil {
		return 0, fmt.Errorf("list the triggers of the box indexes: %w", err)
	}
	for _, name := range names {
		if err := execAll(ctx, conn, "DROP TRIGGER "+quote(name)); err != nil {
			return 0, fmt.Errorf("drop the trigger %s: %w", name, err)
		}
	}
	return len(names), nil
}

// dropBoxes drops the indexes holding no field any more.
func dropBoxes(ctx context.Context, conn *sql.Conn, kept map[string]string) error {
	names, err := readStrings(ctx, conn, `SELECT name FROM pragma_table_list
		WHERE schema = 'main' AND type = 'virtual' AND substr(name, 1, 5) = ?`, schema.BoxPrefix)
	if err != nil {
		return fmt.Errorf("list the box indexes: %w", err)
	}
	held := slices.Collect(maps.Values(kept))
	for _, name := range names {
		if slices.Contains(held, name) {
			continue
		}
		if err := execAll(ctx, conn, "DROP TABLE "+quote(name)); err != nil {
			return fmt.Errorf("drop the index %s: %w", name, err)
		}
	}
	return nil
}

// renameBoxes gives each index kept its name, all of them out of the way first, so that two may swap
// theirs and a change of case is taken.
func renameBoxes(ctx context.Context, conn *sql.Conn, kept map[string]string) error {
	var away, back []string
	for i, name := range slices.Sorted(maps.Keys(kept)) {
		if kept[name] == name {
			continue
		}
		temporary := quote(fmt.Sprintf("%s%d", boxMove, i))
		away = append(away, "ALTER TABLE "+quote(kept[name])+" RENAME TO "+temporary)
		back = append(back, "ALTER TABLE "+temporary+" RENAME TO "+quote(name))
	}
	if err := execAll(ctx, conn, append(away, back...)...); err != nil {
		return fmt.Errorf("rename the box indexes: %w", err)
	}
	return nil
}

func fillBox(ctx context.Context, conn *sql.Conn, box boxIndex) error {
	return execAll(ctx, conn,
		"CREATE VIRTUAL TABLE "+quote(box.name)+" USING rtree(id, xmin, xmax, ymin, ymax)",
		"INSERT INTO "+quote(box.name)+" SELECT record."+quote(columnRowID)+", "+boxEdges+
			" FROM "+quote(box.table)+" AS record, json_each("+schema.BoxFunction+"(record."+quote(box.field)+"))")
}

const boxEdges = "value->>0, value->>1, value->>2, value->>3"

// boxTriggers keep an index with its column, whatever writes it.
func boxTriggers(box boxIndex) []string {
	index, column, key := quote(box.name), quote(box.field), quote(columnRowID)
	insert := "INSERT OR REPLACE INTO " + index + " SELECT new." + key + ", " + boxEdges +
		" FROM json_each(" + schema.BoxFunction + "(new." + column + "));"
	remove := "DELETE FROM " + index + " WHERE id = old." + key + ";"
	bodies := []string{
		"AFTER INSERT ON " + quote(box.table) + " BEGIN " + insert,
		"AFTER UPDATE ON " + quote(box.table) + " WHEN old." + column + " IS NOT new." + column +
			" OR old." + key + " IS NOT new." + key + " BEGIN " + remove + " " + insert,
		"AFTER DELETE ON " + quote(box.table) + " BEGIN " + remove,
	}
	statements := make([]string, len(bodies))
	for i, body := range bodies {
		statements[i] = "CREATE TRIGGER " + quote(box.name+boxEvents[i]) + " " + body + " END"
	}
	return statements
}
