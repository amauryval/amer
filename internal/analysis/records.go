package analysis

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/store"
)

// maxExact is the largest integer a DOUBLE keeps exact.
const maxExact = 1 << 53

// held is what the values of a column of SQLite are, which each row may change.
type held struct {
	integers, reals, texts, blobs bool
	large                         bool // an integer a DOUBLE would not keep
}

// text writes a value as it is staged, nil for NULL, and notes what it is.
func (h *held) text(value any) driver.Value {
	switch v := value.(type) {
	case nil:
		return nil
	case int64:
		h.integers, h.large = true, h.large || v > maxExact || v < -maxExact
		return strconv.FormatInt(v, 10)
	case float64:
		h.reals = true
		return strconv.FormatFloat(v, 'g', -1, 64)
	case []byte:
		h.blobs = true
		return hex.EncodeToString(v)
	case time.Time:
		h.texts = true
		return v.Format(time.RFC3339Nano)
	default:
		h.texts = true
		return fmt.Sprint(v)
	}
}

// read is how a staged column is read, so that no digit is lost: declared is the type of SQLite, told
// for a column without any value. One of neither is a NULL of no type, which every function takes.
func (h *held) read(column, declared string) string {
	numbers := h.integers || h.reals
	switch {
	case h.texts || h.blobs && numbers || h.reals && h.large:
		return column
	case h.blobs:
		return "unhex(" + column + ")"
	case h.reals:
		return "CAST(" + column + " AS DOUBLE)"
	case h.integers:
		return "CAST(" + column + " AS BIGINT)"
	}
	kinds := map[string]string{"INTEGER": "BIGINT", "REAL": "DOUBLE", "TEXT": "VARCHAR", "BLOB": "BLOB"}
	if kind, known := kinds[strings.ToUpper(declared)]; known {
		return "CAST(NULL AS " + kind + ")"
	}
	return "NULL"
}

// gather reads the records of a source row by row into a table of DuckDB, staged as text, and names
// a view over it giving each column its type.
func (a *Analyzer) gather(ctx context.Context, conn *sql.Conn, name, staged string, source Source) (err error) {
	if source.query == "" {
		return fmt.Errorf("%w: it names no records nor file", ErrQuestion)
	}
	rows, err := a.storage.Query(ctx, source.query, source.args...)
	if err != nil {
		return refused(err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	columns, err := rows.ColumnTypes()
	if err != nil {
		return refused(err)
	}
	table := stagingName + "." + staged
	made := make([]string, len(columns))
	for i := range made {
		made[i] = fmt.Sprintf("c%d VARCHAR", i)
	}
	if _, err := conn.ExecContext(ctx, "CREATE TABLE "+table+" ("+strings.Join(made, ", ")+")"); err != nil {
		return blamed(ErrQuestion, err)
	}
	kinds := make([]held, len(columns))
	if err := appendRows(conn, staged, rows, kinds); err != nil {
		return err
	}
	given := make([]string, len(columns))
	for i, column := range columns {
		given[i] = kinds[i].read(fmt.Sprintf("c%d", i), column.DatabaseTypeName()) + " AS " +
			duck.Identifier(column.Name())
	}
	view := "CREATE VIEW " + duck.Identifier(name) + " AS SELECT " + strings.Join(given, ", ") + " FROM " + table
	if _, err := conn.ExecContext(ctx, view); err != nil {
		return blamed(ErrQuestion, err)
	}
	return nil
}

// refused tells a question SQLite does not take from a storage that closes.
func refused(err error) error {
	if errors.Is(err, store.ErrClosed) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrQuestion, err)
}

// appendRows appends the rows, which DuckDB takes by chunks.
func appendRows(conn *sql.Conn, table string, rows *sql.Rows, kinds []held) error {
	return conn.Raw(func(raw any) (err error) {
		connection, ok := raw.(driver.Conn)
		if !ok {
			return errors.New("not a connection of DuckDB")
		}
		appender, err := duckdb.NewAppenderFromConn(connection, stagingName, table)
		if err != nil {
			return fmt.Errorf("append the records: %w", err)
		}
		defer func() { err = errors.Join(err, appender.Close()) }()
		values, targets := make([]any, len(kinds)), make([]any, len(kinds))
		for i := range values {
			targets[i] = &values[i]
		}
		staged := make([]driver.Value, len(kinds))
		for rows.Next() {
			if err := rows.Scan(targets...); err != nil {
				return refused(err)
			}
			for i, value := range values {
				staged[i] = kinds[i].text(value)
			}
			if err := appender.AppendRow(staged...); err != nil {
				return blamed(ErrQuestion, err)
			}
		}
		if err := rows.Err(); err != nil {
			return refused(err)
		}
		return nil
	})
}
