package store

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

var (
	// unwritten is what the SQL of a table may say that a rebuild would not write back.
	unwritten = regexp.MustCompile(`(?i)\b(CHECK\s*\(|AS\s*\(|COLLATE\b|STRICT\b|WITHOUT\s+ROWID\b|` +
		`DEFERRABLE\b|AUTOINCREMENT\b|ON\s+(CONFLICT|UPDATE)\b)`)
	tableConstraint = regexp.MustCompile(`(?i)^\s*(CONSTRAINT\s+\S+\s+)?(UNIQUE|FOREIGN)\b`)
)

func describeExisting(ctx context.Context, db querier, current *resolved) (map[string]schema.Existing, error) {
	existing := map[string]schema.Existing{}
	for name, table := range current.schema.Tables {
		indexes, err := readIndexes(ctx, db, name)
		if err != nil {
			return nil, fmt.Errorf("table %q: %w", name, err)
		}
		opaque, err := isOpaque(ctx, db, name, indexes)
		if err != nil {
			return nil, fmt.Errorf("table %q: %w", name, err)
		}
		existing[name] = schema.Existing{Table: table, Columns: current.columns[name], Indexes: indexes,
			Described: current.rules.Described(name), Opaque: opaque}
	}
	return existing, nil
}

// isOpaque reports a table a rebuild would not leave as it is.
func isOpaque(ctx context.Context, db querier, name string, indexes []schema.Index) (bool, error) {
	if slices.ContainsFunc(indexes, func(i schema.Index) bool {
		return i.Partial || i.Special || slices.Contains(i.Columns, "")
	}) {
		return true, nil
	}
	// A trigger or a view naming the table, and a foreign key to another column than an id.
	found, err := readStrings(ctx, db, `SELECT coalesce(sql, '') FROM sqlite_schema
		WHERE type IN ('trigger', 'view') AND substr(name, 1, 1) <> '_'
		UNION ALL SELECT 'foreign' FROM pragma_foreign_key_list(?1) WHERE lower(coalesce("to", '')) <> 'id'`, name)
	if err != nil {
		return false, fmt.Errorf("read what depends on the table: %w", err)
	}
	mention := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(name) + `\b`)
	if slices.ContainsFunc(found, func(sql string) bool { return sql == "foreign" || mention.MatchString(sql) }) {
		return true, nil
	}
	sql, err := readStrings(ctx, db, "SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = ?", name)
	if err != nil {
		return false, fmt.Errorf("read the SQL of the table: %w", err)
	}
	return len(sql) > 0 && opaqueSQL(sql[0]), nil
}

func opaqueSQL(sql string) bool {
	bare := sqlTokens.ReplaceAllStringFunc(sql, func(token string) string {
		if strings.HasPrefix(token, "--") || strings.HasPrefix(token, "/*") {
			return " "
		}
		return "x"
	})
	return unwritten.MatchString(bare) || slices.ContainsFunc(elements(bare), tableConstraint.MatchString)
}

// elements splits the body of a CREATE TABLE at its commas.
func elements(sql string) []string {
	var found []string
	depth, start := 0, 0
	for i, sign := range sql {
		switch sign {
		case '(':
			if depth++; depth == 1 {
				start = i + 1
			}
		case ')':
			if depth--; depth == 0 {
				found = append(found, sql[start:i])
			}
		case ',':
			if depth == 1 {
				found = append(found, sql[start:i])
				start = i + 1
			}
		}
	}
	return found
}
