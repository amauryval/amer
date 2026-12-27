package store

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// movedRelation is a relation a migration makes a list, its values kept aside while it runs.
type movedRelation struct {
	schema.ListRename
	kept string
}

// keepRelations sets aside, before the script of a migration drops them, the values of the relations
// its block makes lists; the other renames are those of lists.
func keepRelations(ctx context.Context, conn *sql.Conn, renames []schema.ListRename) (
	moved []movedRelation, lists []schema.ListRename, err error,
) {
	for _, r := range renames {
		references, err := readReferences(ctx, conn, r.Table)
		if err != nil {
			return nil, nil, err
		}
		if references[strings.ToLower(r.Was)] == "" {
			lists = append(lists, r)
			continue
		}
		kept := fmt.Sprintf("temp.%s", quote(fmt.Sprintf("_amer_moved_%d", len(moved))))
		if err := execAll(ctx, conn, "CREATE TABLE "+kept+" AS SELECT id AS record, "+quote(r.Was)+
			" AS target FROM main."+quote(r.Table)+" WHERE "+quote(r.Was)+" IS NOT NULL"); err != nil {
			return nil, nil, fmt.Errorf("table %q, field %q: keep the relation: %w", r.Table, r.Was, err)
		}
		moved = append(moved, movedRelation{ListRename: r, kept: kept})
	}
	return moved, lists, nil
}

// fillLists puts each value kept first of its list, when its record is one of the list's table.
func fillLists(ctx context.Context, conn *sql.Conn, s *schema.Schema, moved []movedRelation) error {
	declared := declaredLinks(s)
	for _, m := range moved {
		at := slices.IndexFunc(declared, func(l link) bool { return l.table == m.Table && l.field == m.Name })
		if at < 0 {
			return fmt.Errorf("table %q, field %q: no such list", m.Table, m.Name)
		}
		list := declared[at]
		if err := execAll(ctx, conn,
			"INSERT INTO "+quote(list.name)+" (record, position, target) SELECT record, 0, target FROM "+m.kept+
				" WHERE record IN (SELECT id FROM "+quote(list.table)+")"+
				" AND target IN (SELECT id FROM "+quote(list.target)+")",
			"DROP TABLE "+m.kept); err != nil {
			return fmt.Errorf("list %s: %w", list.name, err)
		}
	}
	return nil
}
