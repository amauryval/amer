package store

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// dropFileIndexes drops the indexes the engine keeps on the file columns, whose names start with _.
func dropFileIndexes(ctx context.Context, conn *sql.Conn) error {
	names, err := readStrings(ctx, conn,
		"SELECT name FROM sqlite_schema WHERE type = 'index' AND substr(name, 1, 6) = '_file_'")
	if err != nil {
		return fmt.Errorf("list the indexes of the files: %w", err)
	}
	for _, name := range names {
		if err := execAll(ctx, conn, "DROP INDEX "+quote(name)); err != nil {
			return fmt.Errorf("drop the index %s: %w", name, err)
		}
	}
	return nil
}

// indexFileColumns indexes each file column that no unique covers, opening a file asking who holds
// it. The target of a list is indexed with its link table.
func indexFileColumns(ctx context.Context, conn *sql.Conn, s *schema.Schema) error {
	number := 0
	for _, name := range slices.Sorted(maps.Keys(s.Tables)) {
		for _, field := range s.Tables[name].Fields {
			if !field.Type.HoldsFiles() || field.Type.IsList() || field.Unique {
				continue
			}
			number++
			index := fmt.Sprintf("_file_%d", number)
			if err := execAll(ctx, conn, "CREATE INDEX "+quote(index)+" ON "+quote(name)+
				" ("+quote(field.Name)+")"); err != nil {
				return fmt.Errorf("index %s.%s: %w", name, field.Name, err)
			}
		}
	}
	return nil
}
