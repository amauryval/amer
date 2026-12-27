package store

import (
	"errors"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

type recordKey struct {
	table, id string
}

// doomed is one record a delete removes, as it was.
type doomed struct {
	table  *table
	id     string
	before Record
}

// Delete removes a record; a base other than 0 is the version expected.
func (t *Tx) Delete(name, id string, base int64) error {
	return t.write(name, func(tbl *table) error {
		if t.deleting[recordKey{tbl.name, id}] {
			return nil
		}
		current, err := t.current(tbl, id, base)
		if err != nil {
			return err
		}
		if err := t.before(tbl, &Change{Table: tbl.name, Op: Delete, Before: current}); err != nil {
			return err
		}
		return t.erase(doomed{table: tbl, id: id, before: current})
	})
}

// erase removes a record and all that goes with it. The records are listed first, without
// recursion, so that cycles end.
func (t *Tx) erase(root doomed) (err error) {
	if t.deleting == nil {
		t.deleting = map[recordKey]bool{}
	}
	plan := []doomed{root}
	t.deleting[recordKey{root.table.name, root.id}] = true
	defer func() {
		for _, d := range plan {
			delete(t.deleting, recordKey{d.table.name, d.id})
		}
	}()
	for i := 0; i < len(plan); i++ {
		if plan, err = t.cascade(plan, plan[i]); err != nil {
			return err
		}
	}
	if err := t.refuse(plan); err != nil {
		return err
	}
	if err := t.beforeCascade(plan[1:]); err != nil {
		return err
	}
	if err := t.empty(plan); err != nil {
		return err
	}
	return t.removeAll(plan)
}

// pointing returns the records pointing at one by the relations of one choice, those being
// deleted left out.
func (t *Tx) pointing(d doomed, choice schema.OnDelete, found func(pointer, string) error) error {
	for _, p := range d.table.pointers {
		if p.field.OnDelete != choice {
			continue
		}
		ids, err := t.ids(p.query, d.id)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if t.deleting[recordKey{p.from.name, id}] {
				continue
			}
			if err := found(p, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *Tx) cascade(plan []doomed, d doomed) ([]doomed, error) {
	err := t.pointing(d, schema.Cascade, func(p pointer, id string) error {
		before, err := t.read(p.from, id)
		if err != nil {
			return err
		}
		t.deleting[recordKey{p.from.name, id}] = true
		plan = append(plan, doomed{table: p.from, id: id, before: before})
		return nil
	})
	return plan, err
}

func (t *Tx) refuse(plan []doomed) error {
	for _, d := range plan {
		err := t.pointing(d, schema.Refuse, func(p pointer, _ string) error {
			return &ReferencedError{Table: p.from.name, Field: p.field.Name}
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (t *Tx) beforeCascade(plan []doomed) error {
	for _, d := range plan {
		before, err := t.read(d.table, d.id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if err := t.before(d.table, &Change{Table: d.table.name, Op: Delete, Before: before}); err != nil {
			return err
		}
	}
	return nil
}

// emptied is one record to withdraw pointers from, and the fields holding them.
type emptied struct {
	table  *table
	id     string
	fields []*schema.Field
}

// empty withdraws the pointers to the doomed records, one update per record.
func (t *Tx) empty(plan []doomed) error {
	var all []*emptied
	found := map[recordKey]*emptied{}
	for _, d := range plan {
		err := t.pointing(d, schema.Empty, func(p pointer, id string) error {
			key := recordKey{p.from.name, id}
			e := found[key]
			if e == nil {
				e = &emptied{table: p.from, id: id}
				found[key] = e
				all = append(all, e)
			}
			if !slices.Contains(e.fields, p.field) {
				e.fields = append(e.fields, p.field)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	for _, e := range all {
		if err := t.withdraw(e); err != nil {
			return err
		}
	}
	return nil
}

func (t *Tx) withdraw(e *emptied) error {
	current, err := t.read(e.table, e.id)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	values := Record{}
	for _, field := range e.fields {
		list, isList := current[field.Name].([]string)
		if !isList {
			values[field.Name] = nil
			continue
		}
		values[field.Name] = slices.DeleteFunc(slices.Clone(list), func(id string) bool {
			return t.deleting[recordKey{field.Target, id}]
		})
	}
	record, w := e.table.input(values)
	_, err = t.change(e.table, e.id, 0, record, w)
	return err
}

// removeAll deletes the records, those found last first; the foreign keys are only checked once
// the request ends, as records may point at each other.
func (t *Tx) removeAll(plan []doomed) (err error) {
	if len(plan[0].table.pointers) > 0 {
		if err := t.deferKeys(1); err != nil {
			return err
		}
		defer func() { err = errors.Join(err, t.deferKeys(-1)) }()
	}
	for i := len(plan) - 1; i >= 0; i-- {
		d := plan[i]
		err := t.remove(d.table, d.id)
		// A hook may have deleted a record found by the cascade.
		if errors.Is(err, ErrNotFound) && i > 0 {
			continue
		}
		if err != nil {
			return err
		}
		t.record(Change{Table: d.table.name, Op: Delete, Before: d.before})
	}
	return nil
}

func (t *Tx) deferKeys(step int) error {
	was := t.deferring
	t.deferring += step
	if was != 0 && t.deferring != 0 {
		return nil
	}
	state := "OFF"
	if t.deferring > 0 {
		state = "ON"
	}
	_, err := t.exec("PRAGMA defer_foreign_keys = " + state)
	return err
}
