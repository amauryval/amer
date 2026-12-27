package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// use runs fn on the writer's connection while the transaction is still open.
func (t *Tx) use(fn func(context.Context, *sql.Conn) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done {
		return errTxDone
	}
	return fn(context.Background(), t.conn)
}

func (t *Tx) exec(query string, args ...any) (int64, error) {
	var affected int64
	err := t.use(func(ctx context.Context, conn *sql.Conn) error {
		result, err := conn.ExecContext(ctx, query, args...)
		if err != nil {
			return err
		}
		affected, err = result.RowsAffected()
		return err
	})
	return affected, err
}

// read returns the record as stored; the unary plus keeps the driver from converting by declared type.
func (t *Tx) read(tbl *table, id string) (Record, error) {
	selected := make([]string, len(tbl.columns))
	for i, name := range tbl.columns {
		selected[i] = "+" + quote(name)
	}
	query := "SELECT " + strings.Join(selected, ", ") + " FROM " + quote(tbl.name) + " WHERE id = ?"
	values := make([]any, len(tbl.columns))
	targets := make([]any, len(tbl.columns))
	for i := range values {
		targets[i] = &values[i]
	}
	err := t.use(func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, query, id).Scan(targets...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read a record of %q: %w", tbl.name, err)
	}
	record := make(Record, len(tbl.columns))
	for i, name := range tbl.columns {
		record[name] = values[i]
	}
	return record, nil
}

func (t *Tx) insert(tbl *table, record Record) error {
	names := slices.Sorted(maps.Keys(record))
	columns := make([]string, len(names))
	args := make([]any, len(names))
	for i, name := range names {
		columns[i], args[i] = quote(name), record[name]
	}
	query := "INSERT INTO " + quote(tbl.name) + " (" + strings.Join(columns, ", ") + ") VALUES (" +
		strings.TrimSuffix(strings.Repeat("?, ", len(names)), ", ") + ")"
	if _, err := t.exec(query, args...); err != nil {
		return statementError(fmt.Sprintf("create in %q", tbl.name), err)
	}
	return nil
}

// update writes the given columns and counts one version more.
func (t *Tx) update(tbl *table, id string, record Record) error {
	version := quote(columnVersion)
	sets := []string{version + " = " + version + " + 1"}
	var args []any
	for _, name := range slices.Sorted(maps.Keys(record)) {
		sets = append(sets, quote(name)+" = ?")
		args = append(args, record[name])
	}
	query := "UPDATE " + quote(tbl.name) + " SET " + strings.Join(sets, ", ") + " WHERE id = ?"
	affected, err := t.exec(query, append(args, id)...)
	if err != nil {
		return statementError(fmt.Sprintf("update in %q", tbl.name), err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (t *Tx) remove(tbl *table, id string) error {
	affected, err := t.exec("DELETE FROM "+quote(tbl.name)+" WHERE id = ?", id)
	if err != nil {
		return statementError(fmt.Sprintf("delete from %q", tbl.name), err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
