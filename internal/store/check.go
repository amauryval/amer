package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

type snapshot struct {
	tables []string
	system []string
}

var linkReference = regexp.MustCompile(`REFERENCES\s+("(?:[^"]|"")*"|\w+)`)

func takeSnapshot(ctx context.Context, db querier) (snapshot, error) {
	tables, err := listTables(ctx, db, "table", "virtual")
	if err != nil {
		return snapshot{}, err
	}
	system, err := readStrings(ctx, db, `SELECT type || ' ' || name || ' ' || coalesce(sql, '')
		FROM sqlite_schema WHERE (substr(tbl_name, 1, 1) = '_' OR substr(name, 1, 1) = '_')
		AND NOT (type = 'trigger' AND substr(name, 1, 5) = ?)
		ORDER BY type, name`, schema.BoxPrefix)
	if err != nil {
		return snapshot{}, fmt.Errorf("read the system tables: %w", err)
	}
	// Renaming a table rewrites the references of the link tables, which a change may do.
	for i, statement := range system {
		if strings.HasPrefix(statement, "table _rel_") {
			system[i] = linkReference.ReplaceAllString(statement, "REFERENCES ?")
		}
	}
	return snapshot{tables: tables, system: system}, nil
}

// listTables returns the tables of the given kinds that are not the engine's nor SQLite's.
func listTables(ctx context.Context, db querier, kinds ...string) ([]string, error) {
	var names []string
	for _, kind := range kinds {
		found, err := readStrings(ctx, db, `SELECT name FROM pragma_table_list
			WHERE schema = 'main' AND type = ? AND substr(name, 1, 1) <> '_'
			AND lower(substr(name, 1, 7)) <> 'sqlite_' ORDER BY name`, kind)
		if err != nil {
			return nil, fmt.Errorf("list the tables: %w", err)
		}
		names = append(names, found...)
	}
	return names, nil
}

func checkNames(series []Series, component string, before, after snapshot) error {
	if !slices.Equal(before.system, after.system) {
		return errors.New("a migration must not create, change or drop what the engine names with the prefix _")
	}
	existing := map[string]bool{}
	for _, name := range before.tables {
		existing[name] = true
	}
	for _, name := range after.tables {
		if existing[name] {
			continue
		}
		if err := checkName(series, component, name); err != nil {
			return err
		}
	}
	return nil
}

func checkName(series []Series, component, name string) error {
	lower := strings.ToLower(name)
	if component != "" {
		if !strings.HasPrefix(lower, component+"_") {
			return fmt.Errorf("table %q: the tables of this component are named %s_…", name, component)
		}
		return nil
	}
	for _, s := range series {
		if strings.HasPrefix(lower, s.Component+"_") {
			return fmt.Errorf("table %q: the prefix %s_ belongs to a component", name, s.Component)
		}
	}
	return nil
}

func checkForeignKeys(ctx context.Context, db querier) error {
	broken, err := readStrings(ctx, db, `SELECT "table" FROM pragma_foreign_key_check LIMIT 1`)
	if err != nil {
		return fmt.Errorf("check the foreign keys: %w", err)
	}
	if len(broken) > 0 {
		return fmt.Errorf("table %q: %w: a foreign key points at nothing", broken[0], ErrConstraint)
	}
	return nil
}

// checkActions refuses a foreign key writing by itself, which would run no hook.
func checkActions(ctx context.Context, db querier) error {
	found, err := readStrings(ctx, db, `SELECT t.name FROM pragma_table_list AS t, pragma_foreign_key_list(t.name) AS f
		WHERE t.schema = 'main' AND t.type = 'table' AND f.on_delete IN ('CASCADE', 'SET NULL', 'SET DEFAULT')
		LIMIT 1`)
	if err != nil {
		return fmt.Errorf("check the foreign keys: %w", err)
	}
	if len(found) > 0 {
		return fmt.Errorf("table %q: a foreign key with ON DELETE CASCADE, SET NULL or SET DEFAULT is refused", found[0])
	}
	return nil
}

func checkColumns(ctx context.Context, db querier) error {
	names, err := listTables(ctx, db, "table")
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := checkTable(ctx, db, name); err != nil {
			return fmt.Errorf("table %q: %w", name, err)
		}
	}
	return nil
}

func checkTable(ctx context.Context, db querier, name string) error {
	columns, err := readColumns(ctx, db, name)
	if err != nil {
		return err
	}
	found := map[string]column{}
	keys := 0
	for _, c := range columns {
		found[c.name] = c
		if c.primaryKey > 0 {
			keys++
		}
	}
	rowid := found[columnRowID]
	if keys != 1 || rowid.primaryKey != 1 || rowid.declared != "INTEGER" {
		return errors.New("_rowid must be declared INTEGER PRIMARY KEY")
	}
	required := map[string]bool{columnID: true, columnCreatedAt: true, columnUpdatedAt: true, columnVersion: true}
	for _, name := range slices.Sorted(maps.Keys(required)) {
		if !found[name].notNull {
			return fmt.Errorf("column %s must be declared and NOT NULL", name)
		}
	}
	if found[columnVersion].declared != "INTEGER" {
		return fmt.Errorf("column %s must be declared INTEGER", columnVersion)
	}
	return checkUniqueID(ctx, db, name, found[columnID])
}

func checkUniqueID(ctx context.Context, db querier, name string, id column) error {
	if id.declared != "TEXT" {
		return errors.New("id must be declared TEXT")
	}
	unique, err := readStrings(ctx, db, `SELECT l.name FROM pragma_index_list(?) AS l
		WHERE l."unique" = 1 AND l.partial = 0
		AND (SELECT group_concat(coalesce(i.name, '')) FROM pragma_index_info(l.name) AS i) = 'id'`, name)
	if err != nil {
		return fmt.Errorf("read the indexes: %w", err)
	}
	if len(unique) == 0 {
		return errors.New("id must be UNIQUE")
	}
	return nil
}
