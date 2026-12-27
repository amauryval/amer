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

// read returns the record as a caller sees it, its lists included.
func (t *Tx) read(tbl *table, id string) (Record, error) {
	values := make([]any, len(tbl.columns))
	targets := make([]any, len(tbl.columns))
	for i := range values {
		targets[i] = &values[i]
	}
	err := t.use(func(ctx context.Context, conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, tbl.query, id).Scan(targets...)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read a record of %q: %w", tbl.name, err)
	}
	record := make(Record, len(tbl.columns)+len(tbl.lists))
	for i, name := range tbl.columns {
		if field := tbl.def.Field(name); field != nil {
			values[i] = field.Serve(values[i])
		}
		record[name] = values[i]
	}
	for _, l := range tbl.lists {
		ids, err := t.ids(l.selectQuery, id)
		if err != nil {
			return nil, fmt.Errorf("read a list of %q: %w", tbl.name, err)
		}
		record[l.field.Name] = ids
	}
	return record, nil
}

// ids returns the one column of a query, never nil.
func (t *Tx) ids(query string, args ...any) ([]string, error) {
	ids := []string{}
	err := t.use(func(ctx context.Context, conn *sql.Conn) error {
		found, err := readStrings(ctx, conn, query, args...)
		ids = append(ids, found...)
		return err
	})
	return ids, err
}

func (t *Tx) writeLists(tbl *table, id string, lists map[string][]string) error {
	for _, l := range tbl.lists {
		targets, written := lists[l.field.Name]
		if !written {
			continue
		}
		if _, err := t.exec(l.deleteQuery, id); err != nil {
			return statementError(fmt.Sprintf("write a list of %q", tbl.name), err)
		}
		for position, target := range targets {
			if _, err := t.exec(l.insertQuery, id, position, target); err != nil {
				return statementError(fmt.Sprintf("write a list of %q", tbl.name), err)
			}
		}
	}
	return nil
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

// remove deletes a record and its own lists.
func (t *Tx) remove(tbl *table, id string) error {
	for _, l := range tbl.lists {
		if _, err := t.exec(l.deleteQuery, id); err != nil {
			return statementError(fmt.Sprintf("delete a list of %q", tbl.name), err)
		}
	}
	affected, err := t.exec("DELETE FROM "+quote(tbl.name)+" WHERE id = ?", id)
	if err != nil {
		return statementError(fmt.Sprintf("delete from %q", tbl.name), err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
