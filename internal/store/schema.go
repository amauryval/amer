package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

const (
	columnRowID     = schema.ColumnRowID
	columnID        = schema.ColumnID
	columnCreatedAt = schema.ColumnCreatedAt
	columnUpdatedAt = schema.ColumnUpdatedAt
	columnVersion   = schema.ColumnVersion
)

type column struct {
	name       string
	declared   string
	notNull    bool
	hasDefault bool
	primaryKey int
}

func readColumns(ctx context.Context, db querier, name string) ([]column, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT name, upper(type), "notnull", upper(coalesce(dflt_value, 'NULL')) <> 'NULL', pk
		FROM pragma_table_xinfo(?) WHERE hidden <> 1 ORDER BY cid`, name)
	if err != nil {
		return nil, fmt.Errorf("read the columns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var columns []column
	for rows.Next() {
		var c column
		if err := rows.Scan(&c.name, &c.declared, &c.notNull, &c.hasDefault, &c.primaryKey); err != nil {
			return nil, fmt.Errorf("read a column: %w", err)
		}
		columns = append(columns, c)
	}
	return columns, rows.Err()
}

// describeColumns returns the columns of every table, as the schema is resolved from them.
func describeColumns(ctx context.Context, db querier) (map[string][]schema.Column, error) {
	names, err := listTables(ctx, db, "table")
	if err != nil {
		return nil, err
	}
	tables := map[string][]schema.Column{}
	for _, name := range names {
		if tables[name], err = describeTable(ctx, db, name); err != nil {
			return nil, fmt.Errorf("table %q: %w", name, err)
		}
	}
	return tables, nil
}

func describeTable(ctx context.Context, db querier, name string) ([]schema.Column, error) {
	columns, err := readColumns(ctx, db, name)
	if err != nil {
		return nil, err
	}
	unique, err := readStrings(ctx, db, `SELECT i.name FROM pragma_index_list(?) AS l, pragma_index_info(l.name) AS i
		WHERE l."unique" = 1 AND l.partial = 0 AND i.name IS NOT NULL
		AND (SELECT count(*) FROM pragma_index_info(l.name)) = 1`, name)
	if err != nil {
		return nil, fmt.Errorf("read the indexes: %w", err)
	}
	references, err := readReferences(ctx, db, name)
	if err != nil {
		return nil, fmt.Errorf("read the foreign keys: %w", err)
	}
	described := make([]schema.Column, len(columns))
	for i, c := range columns {
		described[i] = schema.Column{Name: c.name, Declared: c.declared, NotNull: c.notNull,
			HasDefault: c.hasDefault, References: references[strings.ToLower(c.name)]}
		for _, u := range unique {
			described[i].Unique = described[i].Unique || u == c.name
		}
	}
	return described, nil
}

// readReferences returns, by column, the table whose id it references alone.
func readReferences(ctx context.Context, db querier, name string) (map[string]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT lower("from"), "table" FROM pragma_foreign_key_list(?)
		WHERE lower("to") = 'id' AND id IN (SELECT id FROM pragma_foreign_key_list(?) GROUP BY id HAVING count(*) = 1)`,
		name, name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	references := map[string]string{}
	for rows.Next() {
		var from, to string
		if err := rows.Scan(&from, &to); err != nil {
			return nil, err
		}
		references[from] = to
	}
	return references, rows.Err()
}

func quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
