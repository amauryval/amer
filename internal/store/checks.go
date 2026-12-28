package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

func compareProblems(a, b schema.Problem) int {
	return cmp.Compare(a.Path, b.Path)
}

// verify asks the database what the schema alone cannot tell: unique values and records pointed at.
func (t *Tx) verify(tbl *table, id string, w *writing) error {
	for _, name := range slices.Sorted(maps.Keys(w.columns)) {
		field := tbl.def.Field(name)
		if field == nil || w.columns[name] == nil {
			continue
		}
		if field.Unique {
			if err := t.checkUnique(tbl, name, id, w.columns[name], w); err != nil {
				return err
			}
		}
		if field.Type.IsReference() {
			if err := t.checkTargets(tbl, field, id, []string{w.columns[name].(string)}, w); err != nil {
				return err
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(w.lists)) {
		if err := t.checkTargets(tbl, tbl.def.Field(name), id, w.lists[name], w); err != nil {
			return err
		}
	}
	return t.checkUniqueIndexes(tbl, id, w)
}

func (t *Tx) checkUnique(tbl *table, name, id string, value any, w *writing) error {
	taken, err := t.exists("SELECT 1 FROM "+quote(tbl.name)+" WHERE "+quote(name)+" = ? AND id <> ?", value, id)
	if taken {
		w.add(name, schema.CodeUnique, nil)
	}
	return err
}

// checkDefaults looks at the unique fields a new record leaves to their default.
func (t *Tx) checkDefaults(tbl *table, w *writing) error {
	columns := t.catalog.existing[tbl.name].Columns
	for _, field := range tbl.def.Fields {
		if _, written := w.columns[field.Name]; written || !field.Unique || !field.HasDefault || w.reported(field.Name) {
			continue
		}
		taken, err := t.exists("SELECT 1 FROM " + quote(tbl.name) + " WHERE " + quote(field.Name) + " = " +
			defaultOf(columns, field.Name))
		if err != nil {
			return err
		}
		if taken {
			w.add(field.Name, schema.CodeUnique, nil)
		}
	}
	return nil
}

// checkTargets accepts the record itself, which is not written yet when created.
func (t *Tx) checkTargets(tbl *table, field *schema.Field, id string, targets []string, w *writing) error {
	for _, target := range targets {
		if field.Target == tbl.name && target == id {
			continue
		}
		problem, err := t.checkTarget(field, target)
		if err != nil {
			return err
		}
		if problem != nil {
			w.add(problem.Path, problem.Code, problem.Params)
			return nil
		}
	}
	return nil
}

// checkTarget tells what is wrong with pointing at a record, nil when nothing.
func (t *Tx) checkTarget(field *schema.Field, id string) (*schema.Problem, error) {
	unknown := &schema.Problem{Path: field.Name, Code: schema.CodeUnknownRecord,
		Params: map[string]any{"table": field.Target}}
	if !field.Type.HoldsFiles() {
		found, err := t.exists("SELECT 1 FROM "+quote(field.Target)+" WHERE id = ?", id)
		if found {
			unknown = nil
		}
		return unknown, err
	}
	types, err := t.ids("SELECT "+quote(schema.FileType)+" FROM "+quote(schema.FilesTable)+" WHERE id = ?", id)
	switch {
	case err != nil || len(types) == 0:
		return unknown, err
	case !field.Takes(types[0]):
		refused := field.AcceptProblem(field.Name)
		return &refused, nil
	default:
		return nil, nil
	}
}

func (t *Tx) exists(query string, args ...any) (bool, error) {
	err := t.use(func(ctx context.Context, conn *sql.Conn) error {
		var one int
		return conn.QueryRowContext(ctx, query, args...).Scan(&one)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check a value: %w", err)
	}
	return true, nil
}
