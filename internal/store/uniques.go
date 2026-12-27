package store

import (
	"fmt"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// uniqueIndex is one unique over several columns, checked before SQLite refuses a write.
type uniqueIndex struct {
	columns []string
	path    string
	// query finds another record: ?1 is the id written, then by column whether it is written and its value.
	query string
}

// uniqueIndexes prepares those a write can be told of: whole, and compared byte by byte.
func uniqueIndexes(existing schema.Existing) []uniqueIndex {
	var uniques []uniqueIndex
	for _, index := range existing.Indexes {
		if index.Unique && !index.Partial && !index.Special && len(index.Columns) > 1 &&
			!slices.Contains(index.Columns, "") {
			uniques = append(uniques, newUniqueIndex(existing, index.Columns))
		}
	}
	return uniques
}

func newUniqueIndex(existing schema.Existing, columns []string) uniqueIndex {
	table := quote(existing.Table.Name)
	conditions := []string{"id <> ?1"}
	for i, column := range columns {
		conditions = append(conditions, fmt.Sprintf(
			"%[1]s = (CASE WHEN ?%[2]d THEN ?%[3]d ELSE "+
				"(SELECT %[1]s FROM %[4]s WHERE id = ?1 UNION ALL SELECT %[5]s LIMIT 1) END) COLLATE BINARY",
			quote(column), 2*i+2, 2*i+3, table, defaultOf(existing.Columns, column)))
	}
	at := max(0, slices.IndexFunc(columns, func(c string) bool { return !slices.Contains(schema.SystemColumns, c) }))
	return uniqueIndex{columns: columns, path: columns[at],
		query: "SELECT 1 FROM " + table + " WHERE " + strings.Join(conditions, " AND ")}
}

// defaultOf is what a column a new record leaves out will hold.
func defaultOf(columns []schema.Column, name string) string {
	i := slices.IndexFunc(columns, func(c schema.Column) bool { return c.Name == name })
	if i < 0 || columns[i].Default == "" {
		return "NULL"
	}
	return "(" + columns[i].Default + ")"
}

// checkUniqueIndexes looks at the uniques a written column touches, but those holding a value
// already refused.
func (t *Tx) checkUniqueIndexes(tbl *table, id string, w *writing) error {
	for _, unique := range tbl.uniques {
		args, touched := []any{id}, false
		for _, column := range unique.columns {
			value, written := w.columns[column]
			args, touched = append(args, written, value), touched || written
		}
		if !touched || slices.ContainsFunc(unique.columns, w.reported) {
			continue
		}
		taken, err := t.exists(unique.query, args...)
		if err != nil {
			return err
		}
		if taken {
			w.add(unique.path, schema.CodeUnique, map[string]any{"fields": slices.Clone(unique.columns)})
		}
	}
	return nil
}
