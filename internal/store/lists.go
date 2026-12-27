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

const (
	linkRebuild = "_rel__rebuild"
	linkMove    = "_rel__moved"
)

// link is one list of relations the schema declares.
type link struct {
	name, table, field, target string
}

func declaredLinks(s *schema.Schema) []link {
	var links []link
	for _, name := range slices.Sorted(maps.Keys(s.Tables)) {
		for _, field := range s.Tables[name].Fields {
			if field.Type == schema.Relations {
				links = append(links, link{schema.LinkTable(name, field.Name), name, field.Name, field.Target})
			}
		}
	}
	return links
}

// syncLists brings the link tables to the declared lists: a table renamed keeps its lists, a list
// no longer declared is dropped.
func syncLists(ctx context.Context, conn *sql.Conn, s *schema.Schema, gone []string) error {
	existing, err := readStrings(ctx, conn, `SELECT name FROM pragma_table_list
		WHERE schema = 'main' AND type = 'table' AND substr(name, 1, 5) = '_rel_' ORDER BY name`)
	if err != nil {
		return fmt.Errorf("list the link tables: %w", err)
	}
	found := map[string]string{}
	for _, name := range existing {
		found[strings.ToLower(name)] = name
	}
	links := declaredLinks(s)
	for _, l := range links {
		if err := followRename(ctx, conn, l, gone, found); err != nil {
			return fmt.Errorf("list %s: %w", l.name, err)
		}
	}
	for _, l := range links {
		_, exists := found[strings.ToLower(l.name)]
		delete(found, strings.ToLower(l.name))
		if err := ensureLink(ctx, conn, l, exists); err != nil {
			return fmt.Errorf("list %s: %w", l.name, err)
		}
	}
	for _, name := range found {
		if err := execAll(ctx, conn, "DROP TABLE "+quote(name)); err != nil {
			return err
		}
	}
	return nil
}

// renameLists moves the link table of each list a step renames, through a name of its own so
// that two lists may swap theirs.
func renameLists(ctx context.Context, conn *sql.Conn, s *schema.Schema, renames []schema.ListRename, gone []string) error {
	declared := declaredLinks(s)
	moves := make([]linkMovement, len(renames))
	for i, r := range renames {
		at := slices.IndexFunc(declared, func(l link) bool { return l.table == r.Table && l.field == r.Name })
		if at < 0 {
			return fmt.Errorf("table %q, field %q: no such list", r.Table, r.Name)
		}
		former, err := formerLink(ctx, conn, r, gone)
		if err != nil {
			return err
		}
		moves[i] = linkMovement{from: former, to: declared[at].name}
	}
	return moveLinks(ctx, conn, moves)
}

// linkMovement is a link table taking another name.
type linkMovement struct{ from, to string }

// moveLinks renames link tables, all of them out of the way first. Their indexes are dropped, for
// syncLists to make again.
func moveLinks(ctx context.Context, conn *sql.Conn, moves []linkMovement) error {
	for i, m := range moves {
		if err := execAll(ctx, conn, "DROP INDEX IF EXISTS "+quote(linkIndex(m.from)),
			"ALTER TABLE "+quote(m.from)+" RENAME TO "+quote(fmt.Sprintf("%s%d", linkMove, i))); err != nil {
			return err
		}
	}
	for i, m := range moves {
		if err := execAll(ctx, conn, "DROP TABLE IF EXISTS "+quote(m.to),
			"ALTER TABLE "+quote(fmt.Sprintf("%s%d", linkMove, i))+" RENAME TO "+quote(m.to)); err != nil {
			return err
		}
	}
	return nil
}

// formerLink finds the link table of a list renamed, under its table or the name the table had.
func formerLink(ctx context.Context, conn *sql.Conn, r schema.ListRename, gone []string) (string, error) {
	for _, table := range append([]string{r.Table}, gone...) {
		found, err := readStrings(ctx, conn, `SELECT name FROM pragma_table_list
			WHERE schema = 'main' AND lower(name) = lower(?)`, schema.LinkTable(table, r.Was))
		if err != nil {
			return "", err
		}
		if len(found) > 0 {
			return found[0], nil
		}
	}
	return "", fmt.Errorf("table %q, field %q: was: no list %q", r.Table, r.Name, r.Was)
}

// followRename renames the link table of a table renamed, whose reference SQLite already rewrote.
func followRename(ctx context.Context, conn *sql.Conn, l link, gone []string, found map[string]string) error {
	if _, exists := found[strings.ToLower(l.name)]; exists {
		return nil
	}
	for _, former := range gone {
		old, exists := found[strings.ToLower(schema.LinkTable(former, l.field))]
		if !exists {
			continue
		}
		references, err := readReferences(ctx, conn, old)
		if err != nil {
			return err
		}
		if !strings.EqualFold(references["record"], l.table) {
			continue
		}
		delete(found, strings.ToLower(old))
		found[strings.ToLower(l.name)] = l.name
		return execAll(ctx, conn, "DROP INDEX IF EXISTS "+quote(linkIndex(old)),
			"ALTER TABLE "+quote(old)+" RENAME TO "+quote(l.name))
	}
	return nil
}

func ensureLink(ctx context.Context, conn *sql.Conn, l link, exists bool) error {
	if !exists {
		return execAll(ctx, conn, createLink(l.name, l), indexLink(l.name))
	}
	references, err := readReferences(ctx, conn, l.name)
	if err != nil {
		return err
	}
	if strings.EqualFold(references["record"], l.table) && strings.EqualFold(references["target"], l.target) {
		return execAll(ctx, conn, indexLink(l.name))
	}
	// The rows whose records both still exist are kept.
	return execAll(ctx, conn, createLink(linkRebuild, l),
		"INSERT INTO "+quote(linkRebuild)+" SELECT record, position, target FROM "+quote(l.name)+
			" WHERE record IN (SELECT id FROM "+quote(l.table)+") AND target IN (SELECT id FROM "+quote(l.target)+")",
		"DROP TABLE "+quote(l.name),
		"ALTER TABLE "+quote(linkRebuild)+" RENAME TO "+quote(l.name),
		indexLink(l.name))
}

func createLink(name string, l link) string {
	return "CREATE TABLE " + quote(name) + " (record TEXT NOT NULL REFERENCES " + quote(l.table) + "(id), " +
		"position INTEGER NOT NULL, target TEXT NOT NULL REFERENCES " + quote(l.target) + "(id), " +
		"PRIMARY KEY (record, position), UNIQUE (record, target))"
}

// linkIndex starts another way than a link table, so that no list can take its name.
func linkIndex(name string) string {
	return "_target" + name
}

func indexLink(name string) string {
	return "CREATE INDEX IF NOT EXISTS " + quote(linkIndex(name)) + " ON " + quote(name) + " (target)"
}

func execAll(ctx context.Context, conn *sql.Conn, statements ...string) error {
	for _, statement := range statements {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
