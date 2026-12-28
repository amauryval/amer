package store

import (
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// Tx is the write transaction of one request, usable until its function returns.
type Tx struct {
	store   *Store
	catalog *catalog
	conn    *sql.Conn
	mu      sync.Mutex
	done    bool
	broken  error
	depth   int
	changes []Change
	// touched is, by table written, whether a visitor sees something of it change.
	touched map[string]bool
	author  author
	// deleting holds the records a delete in progress is removing.
	deleting  map[recordKey]bool
	deferring int
}

// Get returns the record, with what this transaction already wrote.
func (t *Tx) Get(name, id string) (Record, error) {
	tbl, err := t.table(name)
	if err != nil {
		return nil, err
	}
	return t.read(tbl, id)
}

// Create adds a record and returns it as stored.
func (t *Tx) Create(name string, values Record) (Record, error) {
	var created Record
	err := t.write(name, func(tbl *table) error {
		var err error
		record, w := tbl.input(values, columnID)
		created, err = t.create(tbl, record, w)
		return err
	})
	return created, err
}

// Update changes the given columns of a record; a base other than 0 is the version expected.
func (t *Tx) Update(name, id string, base int64, values Record) (Record, error) {
	var updated Record
	err := t.write(name, func(tbl *table) error {
		var err error
		record, w := tbl.input(values)
		updated, err = t.change(tbl, id, base, record, w)
		return err
	})
	return updated, err
}

func (t *Tx) create(tbl *table, record Record, w *writing) (Record, error) {
	id, given, valid := recordID(record)
	if !valid {
		w.add(columnID, schema.CodeType, map[string]any{"type": columnID})
	}
	now := formatInstant(time.Now())
	record[columnID], record[columnVersion] = id, int64(1)
	record[columnCreatedAt], record[columnUpdatedAt] = now, now
	change := &Change{Table: tbl.name, Op: Create, After: record}
	if err := t.before(tbl, change); err != nil {
		return nil, err
	}
	tbl.encode(change.After, slices.Sorted(maps.Keys(change.After)), w)
	tbl.missing(change.After, w)
	if given {
		if err := t.checkUnique(tbl, columnID, "", id, w); err != nil {
			return nil, err
		}
	}
	if err := t.verify(tbl, id, w); err != nil {
		return nil, err
	}
	if err := t.checkDefaults(tbl, w); err != nil {
		return nil, err
	}
	if err := w.err(); err != nil {
		return nil, err
	}
	if err := t.insert(tbl, w.columns); err != nil {
		return nil, err
	}
	if err := t.writeLists(tbl, id, w.lists); err != nil {
		return nil, err
	}
	stored, err := t.read(tbl, id)
	if err != nil {
		return nil, err
	}
	t.record(Change{Table: tbl.name, Op: Create, After: stored})
	return stored, nil
}

func (t *Tx) change(tbl *table, id string, base int64, record Record, w *writing) (Record, error) {
	current, err := t.current(tbl, id, base)
	if err != nil {
		return nil, err
	}
	written, err := t.completed(tbl, current, record)
	if err != nil {
		return nil, err
	}
	tbl.encode(written, slices.Sorted(maps.Keys(written)), w)
	if err := t.verify(tbl, id, w); err != nil {
		return nil, err
	}
	if err := w.err(); err != nil {
		return nil, err
	}
	if err := t.update(tbl, id, w.columns); err != nil {
		return nil, err
	}
	maps.DeleteFunc(w.lists, func(name string, targets []string) bool {
		return rules.SameValue(current[name], targets)
	})
	if err := t.writeLists(tbl, id, w.lists); err != nil {
		return nil, err
	}
	stored, err := t.read(tbl, id)
	if err != nil {
		return nil, err
	}
	t.record(Change{Table: tbl.name, Op: Update, Before: current, After: stored})
	return stored, nil
}

// completed runs the before hooks of an update and returns the columns to write.
func (t *Tx) completed(tbl *table, current, record Record) (Record, error) {
	proposed := current.clone()
	for name, value := range record {
		proposed[name] = value
	}
	version, ok := current[columnVersion].(int64)
	if !ok {
		return nil, fmt.Errorf("table %q: %s is not an integer", tbl.name, columnVersion)
	}
	proposed[columnVersion] = version + 1
	proposed[columnUpdatedAt] = formatInstant(time.Now())
	change := &Change{Table: tbl.name, Op: Update, Before: current, After: proposed.clone()}
	if err := t.before(tbl, change); err != nil {
		return nil, err
	}
	written := Record{columnUpdatedAt: proposed[columnUpdatedAt]}
	for name, value := range change.After {
		if _, given := record[name]; name != columnVersion && (given || !rules.SameValue(value, proposed[name])) {
			written[name] = value
		}
	}
	return written, nil
}

func (t *Tx) current(tbl *table, id string, base int64) (Record, error) {
	current, err := t.read(tbl, id)
	if err != nil {
		return nil, err
	}
	if base != 0 && current[columnVersion] != base {
		return nil, &ConflictError{Current: current, table: tbl.name}
	}
	return current, nil
}

func (t *Tx) table(name string) (*table, error) {
	tbl, ok := t.catalog.tables[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownTable, name)
	}
	return tbl, nil
}

func (t *Tx) record(change Change) {
	t.touch(change)
	if len(t.store.hooks[change.Table]) > 0 {
		change.Author = t.author.who
		t.changes = append(t.changes, change.clone())
	}
}

// touch notes the table written for the listener, without keeping anything of the record. A file
// is told of by the tables holding it.
func (t *Tx) touch(change Change) {
	if t.store.listener == nil || change.Table == schema.FilesTable || t.touched[change.Table] {
		return
	}
	t.signal(change.Table, rules.VisitorSees(t.catalog.schema.Tables[change.Table], change.Before, change.After))
}

func (t *Tx) signal(table string, visitorSees bool) {
	if t.store.listener == nil {
		return
	}
	if t.touched == nil {
		t.touched = map[string]bool{}
	}
	t.touched[table] = t.touched[table] || visitorSees
}

func (t *Tx) close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.done = true
}
