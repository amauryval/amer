package store

import (
	"context"
	"fmt"
	"strings"
)

const (
	columnRowID     = "_rowid"
	columnID        = "id"
	columnCreatedAt = "created_at"
	columnUpdatedAt = "updated_at"
	columnVersion   = "_version"
)

var systemColumns = []string{columnRowID, columnID, columnCreatedAt, columnUpdatedAt, columnVersion}

type column struct {
	name       string
	declared   string
	notNull    bool
	primaryKey int
}

type table struct {
	name    string
	columns []string
	known   map[string]bool
}

func readColumns(ctx context.Context, db querier, name string) ([]column, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT name, upper(type), "notnull", pk FROM pragma_table_xinfo(?) WHERE hidden <> 1 ORDER BY cid`, name)
	if err != nil {
		return nil, fmt.Errorf("read the columns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var columns []column
	for rows.Next() {
		var c column
		if err := rows.Scan(&c.name, &c.declared, &c.notNull, &c.primaryKey); err != nil {
			return nil, fmt.Errorf("read a column: %w", err)
		}
		columns = append(columns, c)
	}
	return columns, rows.Err()
}

// loadTables returns the tables a record can be written to, without their _rowid.
func loadTables(ctx context.Context, db querier) (map[string]*table, error) {
	names, err := listTables(ctx, db, "table")
	if err != nil {
		return nil, err
	}
	tables := map[string]*table{}
	for _, name := range names {
		columns, err := readColumns(ctx, db, name)
		if err != nil {
			return nil, err
		}
		t := &table{name: name, known: map[string]bool{}}
		for _, c := range columns {
			if c.name != columnRowID {
				t.columns = append(t.columns, c.name)
				t.known[c.name] = true
			}
		}
		tables[name] = t
	}
	return tables, nil
}

func quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
