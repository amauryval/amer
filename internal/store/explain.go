package store

import (
	"context"
	"regexp"
	"slices"
	"strings"
)

var refusedBySQL = regexp.MustCompile(`(NOT NULL|UNIQUE) constraint failed: ([^()']+?)(?: \(\d+\))?$`)

// explain says how many records break the required or unique field a statement failed on, the error
// being returned as it is when the tables in place cannot tell.
func (s *Store) explain(ctx context.Context, failure error) error {
	found := refusedBySQL.FindStringSubmatch(failure.Error())
	if found == nil {
		return failure
	}
	var table string
	var columns []string
	for _, named := range strings.Split(found[2], ", ") {
		of, column, _ := strings.Cut(named, ".")
		table = strings.TrimRight(strings.TrimPrefix(of, "rebuild_of_"), "_")
		columns = append(columns, column)
	}
	constraint, query := "required", "SELECT count(*) FROM "+quote(table)+" WHERE "+quote(columns[0])+" IS NULL"
	if found[1] == "UNIQUE" {
		constraint, query = "unique", duplicates(table, columns)
	}
	var records int
	if !s.hasColumns(ctx, table, columns) || s.writer.QueryRowContext(ctx, query).Scan(&records) != nil || records == 0 {
		return failure
	}
	return breaking(records, constraint, table, strings.Join(columns, ", "))
}

// hasColumns matters because SQLite reads a quoted name it does not know as a text.
func (s *Store) hasColumns(ctx context.Context, table string, columns []string) bool {
	existing, err := readColumns(ctx, s.writer, table)
	if err != nil {
		return false
	}
	return !slices.ContainsFunc(columns, func(name string) bool {
		return !slices.ContainsFunc(existing, func(c column) bool { return c.name == name })
	})
}

func duplicates(table string, columns []string) string {
	quoted := make([]string, len(columns))
	for i, name := range columns {
		quoted[i] = quote(name)
	}
	list := strings.Join(quoted, ", ")
	return "SELECT coalesce(sum(held), 0) FROM (SELECT count(*) AS held FROM " + quote(table) + " WHERE " +
		strings.Join(quoted, " IS NOT NULL AND ") + " IS NOT NULL GROUP BY " + list + " HAVING count(*) > 1)"
}
