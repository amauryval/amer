package store

import (
	"context"
	"fmt"
	"slices"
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
	fallback   string // the SQL of the default, "" when none
	primaryKey int
}

func readColumns(ctx context.Context, db querier, name string) ([]column, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT name, upper(type), "notnull",
		CASE WHEN upper(coalesce(dflt_value, 'NULL')) = 'NULL' THEN '' ELSE dflt_value END, pk
		FROM pragma_table_xinfo(?) WHERE hidden <> 1 ORDER BY cid`, name)
	if err != nil {
		return nil, fmt.Errorf("read the columns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var columns []column
	for rows.Next() {
		var c column
		if err := rows.Scan(&c.name, &c.declared, &c.notNull, &c.fallback, &c.primaryKey); err != nil {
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
	indexes, err := readIndexes(ctx, db, name)
	if err != nil {
		return nil, err
	}
	references, err := readReferences(ctx, db, name)
	if err != nil {
		return nil, fmt.Errorf("read the foreign keys: %w", err)
	}
	described := make([]schema.Column, len(columns))
	for i, c := range columns {
		described[i] = schema.Column{Name: c.name, Declared: c.declared, NotNull: c.notNull,
			HasDefault: c.fallback != "", Default: c.fallback, References: references[strings.ToLower(c.name)]}
		described[i].Unique = slices.ContainsFunc(indexes, func(index schema.Index) bool {
			return index.Unique && !index.Partial && len(index.Columns) == 1 && index.Columns[0] == c.name
		})
	}
	return described, nil
}

// readIndexes returns the indexes of a table, their columns in order, "" for an expression.
func readIndexes(ctx context.Context, db querier, name string) ([]schema.Index, error) {
	rows, err := db.QueryContext(ctx, `SELECT l.name, l."unique", l.partial, l.origin = 'c', coalesce(i.name, ''),
		i."desc" <> 0 OR upper(i.coll) <> 'BINARY'
		FROM pragma_index_list(?) AS l, pragma_index_xinfo(l.name) AS i
		WHERE i."key" = 1 AND substr(l.name, 1, 1) <> '_'
		ORDER BY l.name, i.seqno`, name)
	if err != nil {
		return nil, fmt.Errorf("read the indexes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var indexes []schema.Index
	for rows.Next() {
		var index schema.Index
		var column string
		var special bool
		if err := rows.Scan(&index.Name, &index.Unique, &index.Partial, &index.Declared, &column, &special); err != nil {
			return nil, fmt.Errorf("read an index: %w", err)
		}
		if last := len(indexes) - 1; last < 0 || indexes[last].Name != index.Name {
			indexes = append(indexes, index)
		}
		last := &indexes[len(indexes)-1]
		last.Columns, last.Special = append(last.Columns, column), last.Special || special
	}
	return indexes, rows.Err()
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
	return schema.Quote(name)
}
