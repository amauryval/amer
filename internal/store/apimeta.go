package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// The tables of the versions kept and of their last uses, by API and number.
var apiTables = []struct{ name, column, create string }{
	{"_api_versions", "content", `CREATE TABLE IF NOT EXISTS _api_versions (api TEXT NOT NULL,
		number INTEGER NOT NULL, content TEXT NOT NULL, PRIMARY KEY (api, number))`},
	{"_api_uses", "used_at", `CREATE TABLE IF NOT EXISTS _api_uses (api TEXT NOT NULL,
		number INTEGER NOT NULL, used_at TEXT NOT NULL, PRIMARY KEY (api, number))`},
}

// initAPITables creates them, bringing over those of a database keyed by number alone, which were
// all of the main API.
func initAPITables(ctx context.Context, conn *sql.Conn) error {
	for _, table := range apiTables {
		former, err := keyedByNumber(ctx, conn, table.name)
		if err != nil {
			return err
		}
		statements := []string{table.create}
		if former {
			statements = []string{
				"SAVEPOINT api_tables",
				"ALTER TABLE " + table.name + " RENAME TO " + table.name + "_former",
				table.create,
				"INSERT INTO " + table.name + " (api, number, " + table.column + ") SELECT 'main', number, " +
					table.column + " FROM " + table.name + "_former",
				"DROP TABLE " + table.name + "_former",
				"RELEASE api_tables",
			}
		}
		for _, statement := range statements {
			if _, err := conn.ExecContext(ctx, statement); err != nil {
				if former {
					_, undone := conn.ExecContext(ctx, "ROLLBACK TO api_tables; RELEASE api_tables")
					err = errors.Join(err, undone)
				}
				return fmt.Errorf("create %s: %w", table.name, err)
			}
		}
	}
	return nil
}

// renameAPI gives a named API its new name, with its versions and their last uses. Its next number
// is after the last of both names, and the former name keeps its own.
func renameAPI(ctx context.Context, conn *sql.Conn, rename schema.APIRename) error {
	_, named, err := readVersions(ctx, conn)
	if err != nil {
		return err
	}
	if !rename.Valid() || len(named[rename.From]) == 0 || len(named[rename.To]) > 0 {
		return fmt.Errorf("rename the API %q to %q: not possible", rename.From, rename.To)
	}
	_, numbers, err := readNumbers(ctx, conn)
	if err != nil {
		return err
	}
	for _, table := range apiTables {
		_, err := conn.ExecContext(ctx, "UPDATE "+table.name+" SET api = ? WHERE api = ?", rename.To, rename.From)
		if err != nil {
			return fmt.Errorf("rename the API in %s: %w", table.name, err)
		}
	}
	return keepNumber(ctx, conn, rename.To, numbers[rename.From])
}

// keyedByNumber reports a table of the former shape, without the column of the API.
func keyedByNumber(ctx context.Context, db querier, table string) (bool, error) {
	columns, err := countOne(ctx, db, "SELECT count(*) FROM pragma_table_info('"+table+"')")
	if err != nil || columns == 0 {
		return false, err
	}
	named, err := countOne(ctx, db, "SELECT count(*) FROM pragma_table_info('"+table+"') WHERE name = 'api'")
	return named == 0, err
}

// readNumbers is the last number of the main API and of each named one ever made; a database never
// opened since holds none.
func readNumbers(ctx context.Context, db querier) (last int, named map[string]int, err error) {
	rows, err := db.QueryContext(ctx, "SELECT key, value FROM _meta WHERE key = ? OR key LIKE ?",
		metaLastVersion, metaLastVersion+":%")
	if err != nil {
		return 0, nil, fmt.Errorf("read the last numbers: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return 0, nil, fmt.Errorf("read a last number: %w", err)
		}
		number, err := strconv.Atoi(value)
		if err != nil {
			return 0, nil, fmt.Errorf("read %s: %w", key, err)
		}
		if api, ofNamed := strings.CutPrefix(key, metaLastVersion+":"); ofNamed {
			if named == nil {
				named = map[string]int{}
			}
			named[api] = number
		} else {
			last = number
		}
	}
	return last, named, rows.Err()
}

// keepNumber keeps the last number taken by an API, "" the main one.
func keepNumber(ctx context.Context, conn *sql.Conn, api string, number int) error {
	key := metaLastVersion
	if api != "" {
		key += ":" + api
	}
	_, err := conn.ExecContext(ctx, `INSERT INTO _meta (key, value) VALUES (?, ?) ON CONFLICT (key)
		DO UPDATE SET value = excluded.value WHERE CAST(excluded.value AS INTEGER) > CAST(value AS INTEGER)`,
		key, strconv.Itoa(number))
	if err != nil {
		return fmt.Errorf("write %s: %w", key, err)
	}
	return nil
}
