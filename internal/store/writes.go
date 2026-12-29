package store

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// Write is one write asked of the API. The values of a create may hold its id, an update and a
// delete name theirs and the version read.
type Write struct {
	Op      Op
	Table   string
	ID      string
	Version int64
	Values  Record
}

// WriteError is the failure of one write of several, Index being its rank.
type WriteError struct {
	Index int
	Err   error
}

func (e *WriteError) Error() string {
	return fmt.Sprintf("write %d: %s", e.Index, e.Err)
}

func (e *WriteError) Unwrap() error {
	return e.Err
}

// Apply runs the writes of by in order in one transaction, all or none, on the fields the API
// serves; none runs unless by may write all their tables. It returns one record per write, nil for
// a delete.
func (s *Store) Apply(ctx context.Context, by rules.Who, writes []Write) ([]Record, error) {
	records := make([]Record, len(writes))
	err := s.Write(ctx, func(tx *Tx) error {
		if err := tx.catalog.bound(ctx); err != nil {
			return err
		}
		if err := tx.allowed(by, writes); err != nil {
			return err
		}
		for i, write := range writes {
			record, err := tx.apply(by, write)
			if err != nil {
				return &WriteError{Index: i, Err: err}
			}
			records[i] = record
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

// allowed tells the first write of a user on a table absent for them, or that they only read.
func (t *Tx) allowed(by rules.Who, writes []Write) error {
	if by.Administrator {
		return nil
	}
	for i, write := range writes {
		if _, ok := rules.Read(t.catalog.schema, write.Table, by); !ok {
			return &WriteError{Index: i, Err: ErrNoTable}
		}
		if !rules.Writes(by, t.catalog.schema.Tables[write.Table]) {
			return &WriteError{Index: i, Err: ErrForbidden}
		}
	}
	return nil
}

// apply runs one write and gives its record, or that of its conflict, as its author reads it.
func (t *Tx) apply(by rules.Who, write Write) (Record, error) {
	view, ok := rules.Read(t.catalog.schema, write.Table, by)
	if !ok {
		return nil, ErrNoTable
	}
	var stored Record
	var err error
	switch {
	case write.Op != Create && write.Version < 1:
		return nil, fmt.Errorf("%s without a version", write.Op)
	case write.Op == Delete:
		err = t.Delete(write.Table, write.ID, write.Version)
	default:
		err = t.write(write.Table, func(tbl *table) error {
			stored, err = t.put(tbl, by, view, write)
			return err
		})
	}
	if err != nil {
		return nil, t.shownConflict(err, by, write.Table)
	}
	if stored == nil {
		return nil, nil
	}
	return view.Only(stored), nil
}

func (t *Tx) put(tbl *table, by rules.Who, view *rules.View, write Write) (Record, error) {
	var allowed []string
	switch write.Op {
	case Create:
		allowed = []string{columnID}
	case Update:
	default:
		return nil, fmt.Errorf("unknown operation %q", write.Op)
	}
	record, w := tbl.servedInput(view, write.Values, allowed...)
	if !by.Administrator {
		if err := t.hiddenTargets(tbl, by, write, record, w); err != nil {
			return nil, err
		}
	}
	if write.Op == Create {
		return t.create(tbl, record, w)
	}
	return t.change(tbl, write.ID, write.Version, record, w)
}

// hiddenTargets refuses, as missing ones are, the records given that a user may not read, but for
// the record written itself and those it already points at.
func (t *Tx) hiddenTargets(tbl *table, by rules.Who, write Write, record Record, w *writing) error {
	own, current := write.ID, Record{}
	if write.Op == Create {
		own, _ = record[columnID].(string)
	} else {
		var err error
		if current, err = t.read(tbl, write.ID); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(record)) {
		field := tbl.def.Field(name)
		if field == nil || field.Target == "" {
			continue
		}
		known := pointedBy(field, current)
		if field.Target == tbl.name {
			known = append(known, own)
		}
		added := slices.DeleteFunc(pointedBy(field, record), func(id string) bool { return slices.Contains(known, id) })
		readable, err := t.readable(by, field.Target, added)
		if err != nil {
			return err
		}
		if !readable {
			w.add(name, schema.CodeUnknownRecord, map[string]any{"table": field.Target})
		}
	}
	return nil
}

// readable reports whether by reads all the records of the table named.
func (t *Tx) readable(by rules.Who, table string, ids []string) (bool, error) {
	view, open := rules.Target(t.catalog.schema, table, by)
	for _, id := range ids {
		if !open {
			return false, nil
		}
		if found, err := t.opens(view, id); err != nil || !found {
			return false, err
		}
	}
	return true, nil
}

func pointedBy(field *schema.Field, record Record) []string {
	return rules.Pointed([]*schema.Field{field}, []map[string]any{record})[field.Target]
}

func (t *Tx) opens(view *rules.View, id string) (bool, error) {
	statement := view.Opens(id)
	return t.exists(statement.SQL, statement.Args...)
}

// servedInput is input for the API, to which a column it does not serve is unknown.
func (t *table) servedInput(view *rules.View, values Record, allowed ...string) (Record, *writing) {
	served := maps.Clone(values)
	maps.DeleteFunc(served, func(name string, _ any) bool {
		return t.def.Field(name) != nil && !view.Has(name)
	})
	record, w := t.input(served, allowed...)
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if _, kept := served[name]; !kept {
			w.add(name, schema.CodeUnknown, nil)
		}
	}
	return record, w
}

// shownConflict leaves in a conflict only what its author reads of the record; a hook may have met
// it on another table than the one written.
func (t *Tx) shownConflict(err error, by rules.Who, written string) error {
	var conflict *ConflictError
	if !errors.As(err, &conflict) {
		return err
	}
	current := conflict.Current
	conflict.Current = nil
	view, ok := rules.Read(t.catalog.schema, cmp.Or(conflict.table, written), by)
	if !ok {
		return err
	}
	id, _ := current[columnID].(string)
	open, failure := t.opens(view, id)
	if failure != nil {
		return failure
	}
	if open {
		conflict.Current = view.Only(current)
	}
	return err
}
