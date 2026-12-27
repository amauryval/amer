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

// Apply runs the writes in order in one transaction, all or none, on the fields the API serves.
// It returns one record per write, nil for a delete.
func (s *Store) Apply(ctx context.Context, writes []Write) ([]Record, error) {
	records := make([]Record, len(writes))
	err := s.Write(ctx, func(tx *Tx) error {
		for i, write := range writes {
			record, err := tx.apply(write)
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

// apply runs one write and gives its record, or that of its conflict, as the administrator reads it.
func (t *Tx) apply(write Write) (Record, error) {
	view, ok := rules.Read(t.catalog.schema, write.Table, true)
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
			stored, err = t.put(tbl, view, write)
			return err
		})
	}
	if err != nil {
		return nil, t.shownConflict(err, write.Table)
	}
	if stored == nil {
		return nil, nil
	}
	return view.Only(stored), nil
}

func (t *Tx) put(tbl *table, view *rules.View, write Write) (Record, error) {
	switch write.Op {
	case Create:
		record, w := tbl.servedInput(view, write.Values, columnID)
		return t.create(tbl, record, w)
	case Update:
		record, w := tbl.servedInput(view, write.Values)
		return t.change(tbl, write.ID, write.Version, record, w)
	default:
		return nil, fmt.Errorf("unknown operation %q", write.Op)
	}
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

// shownConflict leaves in a conflict only what a read of its table gives; a hook may have met it on
// another table than the one written.
func (t *Tx) shownConflict(err error, written string) error {
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		if view, ok := rules.Read(t.catalog.schema, cmp.Or(conflict.table, written), true); ok {
			conflict.Current = view.Only(conflict.Current)
		}
	}
	return err
}
